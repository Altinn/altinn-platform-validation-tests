import { check } from "k6";

import { CreateRightHolderQuery } from "../../../../clients/access-management-bff/connection/connection.types.js";
import { ConnectionClient } from "../../../../clients/access-management-bff/connection/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Adds an existing party, typically an organization, as a right holder to a
 * reportee. To add a person by national identity number, use
 * {@link CreatePersonRightHolder}.
 *
 * @param {ConnectionClient} connectionClient Client for the connection
 * endpoints.
 * @param {string} partyUuid Party UUID of the reportee.
 * @param {CreateRightHolderQuery|null} [queryParams] Optional query
 * parameters. Use {@link CreateRightHolderQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {string|null} Party UUID of the added right holder.
 */
export function CreateRightHolder(
    connectionClient,
    partyUuid,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => connectionClient.CreateRightHolder(
            partyUuid,
            queryParams,
            labels,
        ),
        "CreateRightHolder",
    );

    /** @type {string|null} */
    let rightHolderPartyUuid = null;

    const succeed = check(res, {
        "CreateRightHolder - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return rightHolderPartyUuid;
    }

    rightHolderPartyUuid = res.body;

    return rightHolderPartyUuid;
}
