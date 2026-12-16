import { check } from "k6";

import { SystemUserFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserClient } from "../../../../clients/access-management-bff/system-user/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the pending system user requests of an organisation.
 *
 * @param {SystemUserClient} systemUserClient Client for the system user
 * endpoints.
 * @param {string} partyUuid Party UUID of the organisation.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<SystemUserFE>|null} The pending system users.
 */
export function GetPendingSystemUsers(
    systemUserClient,
    partyUuid,
    labels = null,
) {
    const res = withRetries(
        () => systemUserClient.GetPendingSystemUsers(partyUuid, labels),
        "GetPendingSystemUsers",
    );

    /** @type {Array<SystemUserFE>|null} */
    let pendingSystemUsers = null;

    const succeed = check(res, {
        "GetPendingSystemUsers - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return pendingSystemUsers;
    }

    check(res, {
        "GetPendingSystemUsers - body is valid": (r) => {
            try {
                pendingSystemUsers = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return pendingSystemUsers;
}
