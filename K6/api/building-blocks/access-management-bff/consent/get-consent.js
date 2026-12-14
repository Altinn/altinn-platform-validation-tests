import { check } from "k6";

import { ConsentFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { ConsentClient } from "../../../../clients/access-management-bff/consent/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets a single consent.
 *
 * @param {ConsentClient} consentClient Client for the consent endpoints.
 * @param {string} consentId Consent UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {ConsentFE|null} The consent.
 */
export function GetConsent(consentClient, consentId, labels = null) {
    const res = withRetries(
        () => consentClient.GetConsent(consentId, labels),
        "GetConsent",
    );

    /** @type {ConsentFE|null} */
    let consent = null;

    const succeed = check(res, {
        "GetConsent - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return consent;
    }

    check(res, {
        "GetConsent - body is valid": (r) => {
            try {
                consent = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return consent;
}
