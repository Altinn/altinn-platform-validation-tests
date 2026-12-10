import { check } from "k6";

import { InstanceClient } from "../../../../clients/access-management-bff/instance/index.js";
import { UpdateInstanceRightsQuery } from "../../../../clients/access-management-bff/instance/instance.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Replaces the rights a party holds on an instance.
 *
 * @param {InstanceClient} instanceClient Client for the instance delegation
 * endpoints.
 * @param {UpdateInstanceRightsQuery|null} [queryParams] Optional query
 * parameters. Use {@link UpdateInstanceRightsQueryBuilder}.
 * @param {Array<string>|null} [body] Keys of the rights to keep.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {string|null} The response from the Access Management API, which the
 * BFF passes on as a string. Null if the request failed.
 */
export function UpdateInstanceRights(
    instanceClient,
    queryParams = null,
    body = null,
    labels = null,
) {
    const res = withRetries(
        () => instanceClient.UpdateInstanceRights(queryParams, body, labels),
        "UpdateInstanceRights",
    );

    /** @type {string|null} */
    let response = null;

    const succeed = check(res, {
        "UpdateInstanceRights - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return response;
    }

    check(res, {
        "UpdateInstanceRights - body is valid": (r) => {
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
