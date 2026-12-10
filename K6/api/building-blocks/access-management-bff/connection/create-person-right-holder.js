import { check } from "k6";

import { PersonInput } from "../../../../clients/access-management-bff/common/common.types.js";
import { ConnectionClient } from "../../../../clients/access-management-bff/connection/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Adds a person, identified by national identity number or username and last
 * name, as a right holder to a reportee.
 *
 * @param {ConnectionClient} connectionClient Client for the connection
 * endpoints.
 * @param {string} partyUuid Party UUID of the reportee.
 * @param {PersonInput|null} [body] The person to add. Use
 * {@link PersonInputBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {string|null} Party UUID of the added right holder.
 */
export function CreatePersonRightHolder(
    connectionClient,
    partyUuid,
    body = null,
    labels = null,
) {
    const res = withRetries(
        () => connectionClient.CreatePersonRightHolder(
            partyUuid,
            body,
            labels,
        ),
        "CreatePersonRightHolder",
    );

    /** @type {string|null} */
    let rightHolderPartyUuid = null;

    const succeed = check(res, {
        "CreatePersonRightHolder - status code is 200": (r) =>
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
