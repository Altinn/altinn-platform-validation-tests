import { check } from "k6";

import { CreateAccessPackageDelegationQuery } from "../../../../clients/access-management-bff/access-package/access-package.types.js";
import { AccessPackageClient } from "../../../../clients/access-management-bff/access-package/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Delegates an access package from one party to another.
 *
 * @param {AccessPackageClient} accessPackageClient Client for the access
 * package endpoints.
 * @param {CreateAccessPackageDelegationQuery|null} [queryParams] Optional
 * query parameters. Use {@link CreateAccessPackageDelegationQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {string|null} The response from the Access Management API, which the
 * BFF passes on as a string. Null if the request failed.
 */
export function CreateAccessPackageDelegation(
    accessPackageClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => accessPackageClient.CreateAccessPackageDelegation(
            queryParams,
            labels,
        ),
        "CreateAccessPackageDelegation",
    );

    /** @type {string|null} */
    let response = null;

    const succeed = check(res, {
        "CreateAccessPackageDelegation - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return response;
    }

    check(res, {
        "CreateAccessPackageDelegation - body is valid": (r) => {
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
