import { fail, group } from "k6";

import { BrukermonsterTestAppClient } from "../../../../clients/apps/brukermonster-test-app/index.js";
import { getItemFromList } from "../../../../helpers.js";
import { AltinnScopes } from "../../../../scopes.js";
import { CreateNewInstance, MoveInstanceToNextProcessStep } from "../../../building-blocks/apps/brukermonster-test-app/index.js";
import { AppInstanceDomainChecks } from "../../../domain-checks/apps/instances.js";
import { AppProcessDomainChecks } from "../../../domain-checks/apps/process.js";
import { appsBaseUrl, fetchExchangedSystemUserToken } from "./commons.js";

export { setup, teardown } from "./commons.js";

const randomize = (__ENV.RANDOMIZE ?? "true") === "true";

/**
 * Test: a system user can submit an instance of an Altinn app.
 *
 * The app gives the jordbruk access package the right to instantiate, write and
 * read, and setup gives the system user jordbruk on the customer. The app has a
 * single data task, so moving the process on from it is what submits the instance.
 *
 * @param {ReturnType<typeof import("./commons.js").setup>} data The arranged system users from setup.
 */
export default async function (data) {
    // Empty outside tt02, where setup has nothing to arrange. See its comment.
    if ((data ?? []).length === 0) {
        return;
    }

    const arranged = getItemFromList(data, randomize);
    const altinnToken = await fetchExchangedSystemUserToken(arranged, [AltinnScopes.INSTANCES.READ, AltinnScopes.INSTANCES.WRITE]);
    const customerPartyId = String(arranged.customer.orgPartyId);

    const appClient = new BrukermonsterTestAppClient(appsBaseUrl("ttd"), {
        getToken: () => altinnToken,
    });

    group("As a system user, I can submit an instance of an app on behalf of my customer", function () {
        const instanceId = group("The system user creates an instance for the customer", function () {
            const created = CreateNewInstance(appClient, {
                instanceOwner: { partyId: customerPartyId },
            });

            if (!AppInstanceDomainChecks.CheckInstanceCreatedForOwner(created, customerPartyId) || !created?.id) {
                fail("cannot submit: the app did not create an instance for the customer");
            }

            return created.id;
        });

        group("Moving the instance on from its only task submits it", function () {
            const [instanceOwnerPartyId, instanceGuid] = instanceId.split("/");

            const processState = MoveInstanceToNextProcessStep(appClient, instanceOwnerPartyId, instanceGuid);

            AppProcessDomainChecks.CheckInstanceSubmitted(processState);
        });
    });
}
