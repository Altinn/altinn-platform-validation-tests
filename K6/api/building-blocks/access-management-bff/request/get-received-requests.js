import { check } from "k6";

import { RequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { GetReceivedRequestsQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the access requests a party has received.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {GetReceivedRequestsQuery|null} [queryParams] Optional query
 * parameters. Use {@link GetReceivedRequestsQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<RequestFE>|null} The received requests.
 */
export function GetReceivedRequests(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.GetReceivedRequests(queryParams, labels),
        "GetReceivedRequests",
    );

    /** @type {Array<RequestFE>|null} */
    let requests = null;

    const succeed = check(res, {
        "GetReceivedRequests - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return requests;
    }

    check(res, {
        "GetReceivedRequests - body is valid": (r) => {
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
