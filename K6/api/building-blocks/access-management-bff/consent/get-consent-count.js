import { check } from "k6";

import { GetConsentCountQuery } from "../../../../clients/access-management-bff/consent/consent.types.js";
import { ConsentClient } from "../../../../clients/access-management-bff/consent/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the number of consent requests a party has.
 *
 * @param {ConsentClient} consentClient Client for the consent endpoints.
 * @param {string} party Party UUID.
 * @param {GetConsentCountQuery|null} [queryParams] Optional query parameters.
 * Use {@link GetConsentCountQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {number|null} The consent request count.
 */
export function GetConsentCount(
    consentClient,
    party,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => consentClient.GetConsentCount(party, queryParams, labels),
        "GetConsentCount",
    );

    /** @type {number|null} */
    let count = null;

    const succeed = check(res, {
        "GetConsentCount - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return count;
    }

    check(res, {
        "GetConsentCount - body is valid": (r) => {
            try {
                count = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return count;
}
