import { check } from "k6";

import { SystemUserClient } from "../../../../clients/access-management-bff/system-user/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Deletes a system user of an organisation.
 *
 * @param {SystemUserClient} systemUserClient Client for the system user
 * endpoints.
 * @param {number} partyId Party id of the organisation.
 * @param {string} systemUserGuid System user UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {boolean} True if the system user was deleted.
 */
export function DeleteSystemUser(
    systemUserClient,
    partyId,
    systemUserGuid,
    labels = null,
) {
    const res = withRetries(
        () =>
            systemUserClient.DeleteSystemUser(
                partyId,
                systemUserGuid,
                labels,
            ),
        "DeleteSystemUser",
    );

    let deleted = false;

    const succeed = check(res, {
        "DeleteSystemUser - status code is 202": (r) =>
            r.status === 202,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return deleted;
    }

    deleted = true;

    return deleted;
}
