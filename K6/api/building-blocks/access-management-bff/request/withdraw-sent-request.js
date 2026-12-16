import { check } from "k6";

import { RequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { WithdrawSentRequestQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Withdraws an access request a party has sent.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {WithdrawSentRequestQuery|null} [queryParams] Optional query
 * parameters. Use {@link WithdrawSentRequestQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {RequestFE|null} The withdrawn request.
 */
export function WithdrawSentRequest(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.WithdrawSentRequest(queryParams, labels),
        "WithdrawSentRequest",
    );

    /** @type {RequestFE|null} */
    let request = null;

    const succeed = check(res, {
        "WithdrawSentRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return request;
    }

    check(res, {
        "WithdrawSentRequest - body is valid": (r) => {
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
