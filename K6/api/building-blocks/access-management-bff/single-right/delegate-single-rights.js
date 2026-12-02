import { check } from "k6";

import { SingleRightClient } from "../../../../clients/access-management-bff/single-right/index.js";
import { DelegateSingleRightsQuery } from "../../../../clients/access-management-bff/single-right/single-right.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Delegates rights on a resource to a party.
 *
 * @param {SingleRightClient} singleRightClient Client for the single right
 * endpoints.
 * @param {DelegateSingleRightsQuery|null} [queryParams] Optional query
 * parameters. Use {@link DelegateSingleRightsQueryBuilder}.
 * @param {Array<string>|null} [body] Keys of the rights to delegate.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {string|null} The response from the Access Management API, which the
 * BFF passes on as a string. Null if the request failed.
 */
export function DelegateSingleRights(
    singleRightClient,
    queryParams = null,
    body = null,
    labels = null,
) {
    const res = withRetries(
        () => singleRightClient.DelegateSingleRights(
            queryParams,
            body,
            labels,
        ),
        "DelegateSingleRights",
    );

    /** @type {string|null} */
    let response = null;

    const succeed = check(res, {
        "DelegateSingleRights - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return response;
    }

    check(res, {
        "DelegateSingleRights - body is valid": (r) => {
            try {
                const parsed = JSON.parse(r.body);
                if (typeof parsed !== "string") {
                    console.log("Response body is not a string");
                    console.log(r.body);
                    return false;
                }
                response = parsed;

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return response;
}
