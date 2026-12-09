import { check } from "k6";

import { Instance } from "../../../clients/storage/instances.types.js";

/**
 * Checks that the app created the instance for the owner it was asked to.
 *
 * @param {Instance|null} instance - What creating the instance answered with.
 * @param {string} partyId - The party the instance was asked for.
 * @returns {boolean} True if the instance was created for that party, false otherwise.
 */
function CheckInstanceCreatedForOwner(instance, partyId) {
    const success = check(instance, {
        "CheckInstanceCreatedForOwner - The instance is owned by the party it was asked for": (created) =>
            !!created?.id && created?.instanceOwner?.partyId === partyId,
    });

    if (!success) {
        console.error(`CheckInstanceCreatedForOwner - expected owner ${partyId}, instance returned: ${JSON.stringify(instance)}`);
    }

    return success;
}

export const AppInstanceDomainChecks = {
    CheckInstanceCreatedForOwner,
};
