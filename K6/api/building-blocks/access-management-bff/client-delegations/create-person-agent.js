import { check } from "k6";

import { CreatePersonAgentQuery } from "../../../../clients/access-management-bff/client-delegations/client-delegations.types.js";
import { ClientDelegationsClient } from "../../../../clients/access-management-bff/client-delegations/index.js";
import { AssignmentDto, PersonInput } from "../../../../clients/access-management-bff/common/common.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Adds a person, identified by national identity number or username and last
 * name, as an agent for a party.
 *
 * @param {ClientDelegationsClient} clientDelegationsClient Client for the
 * client delegation endpoints.
 * @param {PersonInput|null} [body] The person to add as agent. Use
 * {@link PersonInputBuilder}.
 * @param {CreatePersonAgentQuery|null} [queryParams] Optional query
 * parameters. Use {@link CreatePersonAgentQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {AssignmentDto|null} The created assignment.
 */
export function CreatePersonAgent(
    clientDelegationsClient,
    body = null,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => clientDelegationsClient.CreatePersonAgent(body, queryParams, labels),
        "CreatePersonAgent",
    );

    /** @type {AssignmentDto|null} */
    let assignment = null;

    const succeed = check(res, {
        "CreatePersonAgent - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return assignment;
    }

    check(res, {
        "CreatePersonAgent - body is valid": (r) => {
            try {
                assignment = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return assignment;
}
