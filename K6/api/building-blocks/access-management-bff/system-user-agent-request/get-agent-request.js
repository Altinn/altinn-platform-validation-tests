import { check } from "k6";

import { SystemUserAgentRequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserAgentRequestClient } from "../../../../clients/access-management-bff/system-user-agent-request/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets an agent system user request.
 *
 * @param {SystemUserAgentRequestClient} systemUserAgentRequestClient Client
 * for the agent system user request endpoints.
 * @param {string} agentRequestId Agent request UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {SystemUserAgentRequestFE|null} The agent request.
 */
export function GetAgentRequest(
    systemUserAgentRequestClient,
    agentRequestId,
    labels = null,
) {
    const res = withRetries(
        () => systemUserAgentRequestClient.GetAgentRequest(
            agentRequestId,
            labels,
        ),
        "GetAgentRequest",
    );

    /** @type {SystemUserAgentRequestFE|null} */
    let agentRequest = null;

    const succeed = check(res, {
        "GetAgentRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return agentRequest;
    }

    check(res, {
        "GetAgentRequest - body is valid": (r) => {
            try {
                agentRequest = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return agentRequest;
}
