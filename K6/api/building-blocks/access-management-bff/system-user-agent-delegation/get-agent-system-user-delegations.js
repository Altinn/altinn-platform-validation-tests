import { check } from "k6";

import { SystemUserAgentDelegationFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserAgentDelegationClient } from "../../../../clients/access-management-bff/system-user-agent-delegation/index.js";
import { GetAgentSystemUserDelegationsQuery } from "../../../../clients/access-management-bff/system-user-agent-delegation/system-user-agent-delegation.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the customers delegated to an agent system user.
 *
 * @param {SystemUserAgentDelegationClient} systemUserAgentDelegationClient
 * Client for the agent system user delegation endpoints.
 * @param {number} partyId Party id of the organisation.
 * @param {string} systemUserGuid System user UUID.
 * @param {GetAgentSystemUserDelegationsQuery|null} [queryParams] Optional
 * query parameters. Use {@link GetAgentSystemUserDelegationsQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<SystemUserAgentDelegationFE>|null} The delegations.
 */
export function GetAgentSystemUserDelegations(
    systemUserAgentDelegationClient,
    partyId,
    systemUserGuid,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => systemUserAgentDelegationClient.GetAgentSystemUserDelegations(
            partyId,
            systemUserGuid,
            queryParams,
            labels,
        ),
        "GetAgentSystemUserDelegations",
    );

    /** @type {Array<SystemUserAgentDelegationFE>|null} */
    let delegations = null;

    const succeed = check(res, {
        "GetAgentSystemUserDelegations - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return delegations;
    }

    check(res, {
        "GetAgentSystemUserDelegations - body is valid": (r) => {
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
