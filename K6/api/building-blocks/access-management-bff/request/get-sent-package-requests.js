import { check } from "k6";

import { EnrichedPackageRequest } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { GetSentPackageRequestsQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the access package requests a party has sent.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {GetSentPackageRequestsQuery|null} [queryParams] Optional query
 * parameters. Use {@link GetSentPackageRequestsQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<EnrichedPackageRequest>|null} The sent package requests.
 */
export function GetSentPackageRequests(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.GetSentPackageRequests(queryParams, labels),
        "GetSentPackageRequests",
    );

    /** @type {Array<EnrichedPackageRequest>|null} */
    let requests = null;

    const succeed = check(res, {
        "GetSentPackageRequests - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return requests;
    }

    check(res, {
        "GetSentPackageRequests - body is valid": (r) => {
            try {
                requests = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return requests;
}
