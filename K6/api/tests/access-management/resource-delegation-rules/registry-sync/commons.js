import { check, fail, sleep } from "k6";
import { Trend } from "k6/metrics";

import { GetResourceDelegationCheckQueryBuilder } from "../../../../../clients/access-management/enduser/connections/index.js";
import { ResourceUpdateResource } from "../../../../building-blocks/resource-registry/resource/index.js";
import { DelegationCheckReasonCode } from "../../../../domain-checks/access-management/resource-delegation.js";
import { getEnduserClients, setup as commonSetup } from "../common.js";
import { buildResource, DELEGABLE_TOGGLE_RESOURCE, getOwnerResourceClient } from "../resources.js";

/**
 * @typedef {import("../../../../../clients/access-management/enduser/connections/connections.types.js").RightCheckDto} RightCheckDto
 * @typedef {import("../common.js").DailyManagerRow} DailyManagerRow
 */

/**
 * Shared by the two propagation tests: each flips the delegable flag of
 * k6-delegable-toggle-resource in the Resource Registry one way, and measures
 * how long the enduser delegation check takes to follow.
 *
 * Since Altinn/altinn-auth#4789 the delegation check reads the flag from Access
 * Management's own copy of the resource, which the import from the registry's
 * change feed keeps up to date. That took 10 to 81 s in at22, at23 and tt02 on
 * 2026-11-25. Three minutes per change leaves room for a slow import, and keeps
 * a test (setting the starting state, then the change) inside k6's default ten
 * minute limit. A change that takes longer than that fails the test.
 *
 * The two tests share the resource, so run them one at a time.
 */
export const TIMEOUT_SECONDS = 180;
const POLL_INTERVAL_SECONDS = 10;

/**
 * Seconds from a change in the registry to the delegation check reflecting it,
 * tagged by the direction of the change.
 */
const propagationSeconds = new Trend("local_resource_propagation_seconds");

/**
 * Reads the test data and makes sure the resource is in the registry.
 *
 * @param {{[key: string]: string}} label k6 request label.
 * @returns {ReturnType<typeof commonSetup>} The test data.
 */
export function propagationSetup(label) {
    const data = commonSetup();

    const res = getOwnerResourceClient().ResourceGetResource(DELEGABLE_TOGGLE_RESOURCE, null, label);

    if (res.status !== 200) {
        fail(`${DELEGABLE_TOGGLE_RESOURCE} is not in the registry (status ${res.status}). Run create-resources.js first.`);
    }

    return data;
}

/**
 * Asks the delegation check whether the resource is refused as not delegable.
 *
 * Straight off the client and without checks: while waiting, a wrong answer is
 * the expected one, and should not count as a failed check every time it comes
 * back. Anything that is not a parseable 200 counts as no answer yet.
 *
 * @param {DailyManagerRow} user The daglig leder.
 * @param {{[key: string]: string}} label k6 request label.
 * @returns {boolean|null} True if every right is refused as not delegable, false
 * if none is, null when there is no answer or the rights disagree.
 */
function refusedAsNotDelegable(user, label) {
    const { connections } = getEnduserClients();

    const res = connections.GetResourceDelegationCheck(
        new GetResourceDelegationCheckQueryBuilder()
            .withParty(user.orgUuid)
            .withResource(DELEGABLE_TOGGLE_RESOURCE)
            .build(),
        label,
    );

    if (res.status !== 200) {
        return null;
    }

    /** @type {Array<RightCheckDto>} */
    let rights = [];

    try {
        rights = JSON.parse(String(res.body))?.rights ?? [];
    } catch (error) {
        return null;
    }

    if (rights.length === 0) {
        return null;
    }

    const refused = rights.map((right) =>
        (right.reasonCodes ?? []).includes(DelegationCheckReasonCode.ResourceNotDelegable));

    if (refused.every(Boolean)) {
        return true;
    }

    return refused.some(Boolean) ? null : false;
}

/**
 * Waits until the delegation check says what is expected, or the time is up.
 *
 * @param {DailyManagerRow} user The daglig leder.
 * @param {boolean} expectRefused Whether the resource should be refused.
 * @param {{[key: string]: string}} label k6 request label for the polling.
 * @returns {number|null} Seconds it took, or null when the time ran out.
 */
function waitForDelegationCheck(user, expectRefused, label) {
    const started = Date.now();

    while ((Date.now() - started) / 1000 < TIMEOUT_SECONDS) {
        if (refusedAsNotDelegable(user, label) === expectRefused) {
            return (Date.now() - started) / 1000;
        }

        sleep(POLL_INTERVAL_SECONDS);
    }

    return null;
}

/**
 * Writes the delegable flag to the registry, as the owner.
 *
 * @param {boolean} delegable The flag to write.
 * @param {{[key: string]: string}} label k6 request label.
 * @returns {boolean} True if the registry took it.
 */
export function writeDelegable(delegable, label) {
    return ResourceUpdateResource(
        getOwnerResourceClient(),
        DELEGABLE_TOGGLE_RESOURCE,
        buildResource(DELEGABLE_TOGGLE_RESOURCE, delegable),
        label,
    );
}

/**
 * Puts the resource in the state a test starts from, and waits until the
 * delegation check agrees. Fails the iteration when it doesn't, since a change
 * measured from the wrong starting state says nothing.
 *
 * @param {DailyManagerRow} user The daglig leder.
 * @param {boolean} delegable The flag to start from.
 * @param {{[key: string]: string}} label k6 request label.
 * @param {{[key: string]: string}} pollLabel k6 request label for the polling.
 * @returns {void}
 */
export function arrangeDelegable(user, delegable, label, pollLabel) {
    if (!writeDelegable(delegable, label)) {
        fail(`cannot continue: the registry did not take delegable=${delegable}`);
    }

    if (waitForDelegationCheck(user, !delegable, pollLabel) === null) {
        fail(`cannot continue: the delegation check did not reflect delegable=${delegable} within ${TIMEOUT_SECONDS} s`);
    }
}

/**
 * Writes the flag and measures how long the delegation check takes to follow.
 * The time is added to local_resource_propagation_seconds, tagged with the
 * direction of the change.
 *
 * @param {DailyManagerRow} user The daglig leder.
 * @param {boolean} delegable The flag to change to.
 * @param {string} direction Tag for the metric, e.g. "to_not_delegable".
 * @param {{[key: string]: string}} label k6 request label.
 * @param {{[key: string]: string}} pollLabel k6 request label for the polling.
 * @returns {boolean} True if the delegation check followed in time.
 */
export function measurePropagation(user, delegable, direction, label, pollLabel) {
    if (!writeDelegable(delegable, label)) {
        return false;
    }

    const seconds = waitForDelegationCheck(user, !delegable, pollLabel);

    if (seconds !== null) {
        propagationSeconds.add(seconds, { direction });
    }

    const passed = check(seconds, {
        "Delegation check reflects the change in time": (s) => s !== null,
    });

    if (!passed) {
        console.error(`${direction}: the delegation check did not reflect delegable=${delegable} within ${TIMEOUT_SECONDS} s`);
    }

    return passed;
}
