import { check } from "k6";

import { SystemUserFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserClient } from "../../../../clients/access-management-bff/system-user/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the system users of an organisation.
 *
 * @param {SystemUserClient} systemUserClient Client for the system user
 * endpoints.
 * @param {number} partyId Party id of the organisation.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<SystemUserFE>|null} The system users.
 */
export function GetSystemUsers(systemUserClient, partyId, labels = null) {
    const res = withRetries(
        () => systemUserClient.GetSystemUsers(partyId, labels),
        "GetSystemUsers",
    );

    /** @type {Array<SystemUserFE>|null} */
    let systemUsers = null;

    const succeed = check(res, {
        "GetSystemUsers - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return systemUsers;
    }

    check(res, {
        "GetSystemUsers - body is valid": (r) => {
            try {
                systemUsers = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return systemUsers;
}
