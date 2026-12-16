import { check } from "k6";

import { EnrichedPackageRequest } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { GetReceivedPackageRequestsQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the access package requests a party has received.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {GetReceivedPackageRequestsQuery|null} [queryParams] Optional query
 * parameters. Use {@link GetReceivedPackageRequestsQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<EnrichedPackageRequest>|null} The received package requests.
 */
export function GetReceivedPackageRequests(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.GetReceivedPackageRequests(queryParams, labels),
        "GetReceivedPackageRequests",
    );

    /** @type {Array<EnrichedPackageRequest>|null} */
    let requests = null;

    const succeed = check(res, {
        "GetReceivedPackageRequests - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return requests;
    }

    check(res, {
        "GetReceivedPackageRequests - body is valid": (r) => {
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
