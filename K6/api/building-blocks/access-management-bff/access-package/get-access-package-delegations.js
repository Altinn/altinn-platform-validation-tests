import { check } from "k6";

import { GetAccessPackageDelegationsQuery } from "../../../../clients/access-management-bff/access-package/access-package.types.js";
import { AccessPackageClient } from "../../../../clients/access-management-bff/access-package/index.js";
import { PackagePermissionFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the access packages delegated between two parties.
 *
 * @param {AccessPackageClient} accessPackageClient Client for the access
 * package endpoints.
 * @param {GetAccessPackageDelegationsQuery|null} [queryParams] Optional query
 * parameters. Use {@link GetAccessPackageDelegationsQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {{[key: string]: Array<PackagePermissionFE>}|null} Access package
 * delegations grouped by area. An empty object if there are none (204).
 */
export function GetAccessPackageDelegations(
    accessPackageClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => accessPackageClient.GetAccessPackageDelegations(
            queryParams,
            labels,
        ),
        "GetAccessPackageDelegations",
    );

    /** @type {{[key: string]: Array<PackagePermissionFE>}|null} */
    let delegations = null;

    const succeed = check(res, {
        "GetAccessPackageDelegations - status code is 200 or 204": (r) =>
            r.status === 200 || r.status === 204,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return delegations;
    }

    if (res.status === 204) {
        return {};
    }

    check(res, {
        "GetAccessPackageDelegations - body is valid": (r) => {
            try {
                delegations = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return delegations;
}
