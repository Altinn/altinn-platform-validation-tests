import { fail, group } from "k6";

import { BrukermonsterTestAppClient } from "../../../../clients/apps/brukermonster-test-app/index.js";
import { appsBaseUrl, getItemFromList } from "../../../../helpers.js";
import { AltinnScopes } from "../../../../scopes.js";
import { AuthenticationBuildingBlocks } from "../../../authentication-imports.js";
import { CreateNewInstance, MoveInstanceToNextProcessStep } from "../../../building-blocks/apps/brukermonster-test-app/index.js";
import { AppProcessDomainChecks } from "../../../domain-checks/apps/process.js";
import { fetchSystemUserToken, getClients } from "./commons.js";

export { setup, teardown } from "./commons.js";

const randomize = (__ENV.RANDOMIZE ?? "true") === "true";

/**
 * Test: a system user can submit an instance of an Altinn app.
 *
 * The app gives the jordbruk access package the right to instantiate, write and
 * read, and setup gives the system user jordbruk on the customer.
 *
 * @param {ReturnType<typeof import("./commons.js").setup>} data The arranged system users from setup.
 */
export default async function (data) {
    // Empty outside tt02, where setup has nothing to arrange. See its comment.
    if ((data ?? []).length === 0) {
        return;
    }

    const arranged = getItemFromList(data, randomize);
    const systemUserToken = await fetchSystemUserToken(arranged, [AltinnScopes.INSTANCES.READ, AltinnScopes.INSTANCES.WRITE]);
    const { clients } = getClients();

    const altinnToken = AuthenticationBuildingBlocks.ExchangeToken(clients.authenticationClient, "maskinporten", { token: systemUserToken });

    if (!altinnToken) {
        fail("cannot call the app: the system user token could not be exchanged for an Altinn token");
    }

    const appClient = new BrukermonsterTestAppClient(appsBaseUrl("ttd", __ENV.ENVIRONMENT), {
        getToken: () => altinnToken,
    });

    group("As a system user, I can submit an instance of an app", function () {
        const instance = CreateNewInstance(appClient, {
            instanceOwner: { partyId: String(arranged.customer.orgPartyId) },
        });

        if (!instance?.id) {
            fail("cannot submit: the app did not create an instance");
        }

        const [instanceOwnerPartyId, instanceGuid] = instance.id.split("/");

        const processState = MoveInstanceToNextProcessStep(appClient, instanceOwnerPartyId, instanceGuid);

        AppProcessDomainChecks.CheckInstanceSubmitted(processState);
    });
}
