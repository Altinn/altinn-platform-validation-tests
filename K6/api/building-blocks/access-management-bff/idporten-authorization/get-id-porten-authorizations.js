import { check } from "k6";

import { IdPortenAuthorizationFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { IdPortenAuthorizationClient } from "../../../../clients/access-management-bff/idporten-authorization/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the ID-porten authorizations of the authenticated user.
 *
 * @param {IdPortenAuthorizationClient} idPortenAuthorizationClient Client for
 * the ID-porten authorization endpoints.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<IdPortenAuthorizationFE>|null} The authorizations.
 */
export function GetIdPortenAuthorizations(
    idPortenAuthorizationClient,
    labels = null,
) {
    const res = withRetries(
        () => idPortenAuthorizationClient.GetIdPortenAuthorizations(labels),
        "GetIdPortenAuthorizations",
    );

    /** @type {Array<IdPortenAuthorizationFE>|null} */
    let authorizations = null;

    const succeed = check(res, {
        "GetIdPortenAuthorizations - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return authorizations;
    }

    check(res, {
        "GetIdPortenAuthorizations - body is valid": (r) => {
            try {
                authorizations = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return authorizations;
}
