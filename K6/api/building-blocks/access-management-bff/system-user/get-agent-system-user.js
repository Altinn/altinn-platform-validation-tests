import { check } from "k6";

import { SystemUserFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserClient } from "../../../../clients/access-management-bff/system-user/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets a single agent system user of an organisation.
 *
 * @param {SystemUserClient} systemUserClient Client for the system user
 * endpoints.
 * @param {number} partyId Party id of the organisation.
 * @param {string} systemUserGuid System user UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {SystemUserFE|null} The agent system user.
 */
export function GetAgentSystemUser(
    systemUserClient,
    partyId,
    systemUserGuid,
    labels = null,
) {
    const res = withRetries(
        () => systemUserClient.GetAgentSystemUser(
            partyId,
            systemUserGuid,
            labels,
        ),
        "GetAgentSystemUser",
    );

    /** @type {SystemUserFE|null} */
    let systemUser = null;

    const succeed = check(res, {
        "GetAgentSystemUser - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return systemUser;
    }

    check(res, {
        "GetAgentSystemUser - body is valid": (r) => {
            try {
                systemUser = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return systemUser;
}
