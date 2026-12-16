import { check } from "k6";

import { RequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { RejectReceivedRequestQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Rejects an access request a party has received.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {RejectReceivedRequestQuery|null} [queryParams] Optional query
 * parameters. Use {@link RejectReceivedRequestQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {RequestFE|null} The rejected request.
 */
export function RejectReceivedRequest(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.RejectReceivedRequest(queryParams, labels),
        "RejectReceivedRequest",
    );

    /** @type {RequestFE|null} */
    let request = null;

    const succeed = check(res, {
        "RejectReceivedRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return request;
    }

    check(res, {
        "RejectReceivedRequest - body is valid": (r) => {
            try {
                request = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return request;
}
