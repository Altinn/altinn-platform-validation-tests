import { check } from "k6";

import { ActiveConsentItemFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { ConsentClient } from "../../../../clients/access-management-bff/consent/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the active consents of a party.
 *
 * @param {ConsentClient} consentClient Client for the consent endpoints.
 * @param {string} party Party UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<ActiveConsentItemFE>|null} The active consents.
 */
export function GetActiveConsents(consentClient, party, labels = null) {
    const res = withRetries(
        () => consentClient.GetActiveConsents(party, labels),
        "GetActiveConsents",
    );

    /** @type {Array<ActiveConsentItemFE>|null} */
    let consents = null;

    const succeed = check(res, {
        "GetActiveConsents - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return consents;
    }

    check(res, {
        "GetActiveConsents - body is valid": (r) => {
            try {
                consents = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return consents;
}
