import { check } from "k6";

import { AppProcessState, InstanceWrite, ProcessNext } from "../../../../clients/apps/brukermonster-test-app/brukermonster-test-app.types.js";
import { BrukermonsterTestAppClient } from "../../../../clients/apps/brukermonster-test-app/index.js";
import { Instance } from "../../../../clients/storage/instances.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Create new instance.
 *
 * @param {BrukermonsterTestAppClient} client Client for the API.
 * @param {InstanceWrite} instance The instance document, which names the instance owner.
 * @param {{[key:string]:string}|null} [labels] Optional k6 request labels.
 * @returns {Instance|null} Parsed response body, or null when the call failed.
 */
export function CreateNewInstance(
    client,
    instance,
    labels = null,
) {
    const res = withRetries(
        () => client.CreateNewInstance(
            instance,
            labels,
        ),
        "CreateNewInstance",
    );

    /** @type {Instance|null} */
    let created = null;

    const success = check(res, {
        "CreateNewInstance - status code is 201": (r) => r.status === 201,
    });

    if (!success) {
        console.log(res.status);
        console.log(res.body);

        return created;
    }

    check(res, {
        "CreateNewInstance - body is valid": (r) => {
            try {
                created = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return created;
}

/**
 * Move instance to next process step.
 *
 * @param {BrukermonsterTestAppClient} client Client for the API.
 * @param {string} instanceOwnerPartyId Instance owner party id.
 * @param {string} instanceGuid Instance UUID.
 * @param {ProcessNext|null} [processNext] Optional action to perform.
 * @param {{[key:string]:string}|null} [labels] Optional k6 request labels.
 * @returns {AppProcessState|null} Parsed response body, or null when the call failed.
 */
export function MoveInstanceToNextProcessStep(
    client,
    instanceOwnerPartyId,
    instanceGuid,
    processNext = null,
    labels = null,
) {
    const res = withRetries(
        () => client.MoveInstanceToNextProcessStep(
            instanceOwnerPartyId,
            instanceGuid,
            processNext,
            labels,
        ),
        "MoveInstanceToNextProcessStep",
    );

    /** @type {AppProcessState|null} */
    let processState = null;

    const success = check(res, {
        "MoveInstanceToNextProcessStep - status code is 200": (r) => r.status === 200,
    });

    if (!success) {
        console.log(res.status);
        console.log(res.body);

        return processState;
    }

    check(res, {
        "MoveInstanceToNextProcessStep - body is valid": (r) => {
            try {
                processState = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return processState;
}
