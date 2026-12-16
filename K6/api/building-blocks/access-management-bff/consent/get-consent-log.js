import { check } from "k6";

import { ConsentLogItemFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { ConsentClient } from "../../../../clients/access-management-bff/consent/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the consent log of a party.
 *
 * @param {ConsentClient} consentClient Client for the consent endpoints.
 * @param {string} party Party UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<ConsentLogItemFE>|null} The consent log.
 */
export function GetConsentLog(consentClient, party, labels = null) {
    const res = withRetries(
        () => consentClient.GetConsentLog(party, labels),
        "GetConsentLog",
    );

    /** @type {Array<ConsentLogItemFE>|null} */
    let consentLog = null;

    const succeed = check(res, {
        "GetConsentLog - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return consentLog;
    }

    check(res, {
        "GetConsentLog - body is valid": (r) => {
            try {
                consentLog = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return consentLog;
}
