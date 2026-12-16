import { check } from "k6";

import { RequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { ConfirmDraftRequestQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Confirms a draft access request, turning it into a pending request.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {ConfirmDraftRequestQuery|null} [queryParams] Optional query
 * parameters. Use {@link ConfirmDraftRequestQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {RequestFE|null} The confirmed request.
 */
export function ConfirmDraftRequest(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.ConfirmDraftRequest(queryParams, labels),
        "ConfirmDraftRequest",
    );

    /** @type {RequestFE|null} */
    let request = null;

    const succeed = check(res, {
        "ConfirmDraftRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return request;
    }

    check(res, {
        "ConfirmDraftRequest - body is valid": (r) => {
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
