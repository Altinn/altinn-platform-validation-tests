import { check } from "k6";

import { RequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { RequestClient } from "../../../../clients/access-management-bff/request/index.js";
import { CreateResourceRequestQuery } from "../../../../clients/access-management-bff/request/request.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Creates an access request for a resource.
 *
 * @param {RequestClient} requestClient Client for the access request
 * endpoints.
 * @param {CreateResourceRequestQuery|null} [queryParams] Optional query
 * parameters. Use {@link CreateResourceRequestQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {RequestFE|null} The created request.
 */
export function CreateResourceRequest(
    requestClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.CreateResourceRequest(queryParams, labels),
        "CreateResourceRequest",
    );

    /** @type {RequestFE|null} */
    let request = null;

    const succeed = check(res, {
        "CreateResourceRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return request;
    }

    check(res, {
        "CreateResourceRequest - body is valid": (r) => {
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
