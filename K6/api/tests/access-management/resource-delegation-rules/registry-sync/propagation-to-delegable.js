import { group } from "k6";

import { getItemFromList, getOptions } from "../../../../../helpers.js";
import { getEnduserClients, getEnduserTokenOpts } from "../commons.js";
import { arrangeDelegable, measurePropagation, propagationSetup, writeDelegable } from "./propagation.js";

const arrangeLabel = { step: "1. Make the resource not delegable and wait for Access Management" };
const changeLabel = { step: "2. Mark the resource delegable and wait for Access Management" };
const pollLabel = { step: "Poll the enduser delegation check" };
const teardownLabel = { step: "Teardown - leave the resource delegable" };

export const options = getOptions([arrangeLabel, changeLabel, pollLabel, teardownLabel]);

/**
 * Reads the test data and makes sure the resource is in the registry.
 *
 * @returns {ReturnType<typeof propagationSetup>} The test data.
 */
export function setup() {
    return propagationSetup(arrangeLabel);
}

/**
 * Test: the Resource Registry marks a resource as delegable again, and the
 * delegation check stops refusing it within TIMEOUT_SECONDS
 * (Altinn/altinn-auth#4860).
 *
 * Starts from a resource that is not delegable, which Access Management has to
 * agree on first, so the time measured is that of this one change. How long it
 * took is reported as local_resource_propagation_seconds{direction:to_delegable}.
 *
 * Not scheduled: it writes to the registry and takes a few minutes. Run it by
 * hand, and not at the same time as propagation-to-not-delegable.js, which uses
 * the same resource.
 *
 * @param {ReturnType<typeof setup>} data The test data read in setup.
 * @returns {void}
 */
export default function (data) {
    const user = getItemFromList(data.users);

    getEnduserClients().tokenGenerator.setTokenGeneratorOptions(getEnduserTokenOpts(user));

    group(arrangeLabel.step, function () {
        arrangeDelegable(user, false, arrangeLabel, pollLabel);
    });

    group(changeLabel.step, function () {
        measurePropagation(user, true, "to_delegable", changeLabel, pollLabel);
    });
}

/**
 * Leaves the resource delegable, whatever happened during the run.
 *
 * @returns {void}
 */
export function teardown() {
    writeDelegable(true, teardownLabel);
}
