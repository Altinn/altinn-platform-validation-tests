import runAddRemoveCcrRoleForClient from "./add-rm-ccr-role-for-client.js";
import { setup as addRmCcrRoleForClientSetup } from "./add-rm-ccr-role-for-client.js";
import runLookUpOnIdportenEmail from "./look-up-on-idporten-email.js";
import runLookUpOnUsername from "./look-up-on-username.js";
import { setup as runLookUpOnUsernameSetup } from "./look-up-on-username.js";

export { handleSummary } from "../../../summary.js";

export function setup() {
    return {
        "runLookUpOnUsername": runLookUpOnUsernameSetup(),
        "addRmCcrRoleForClient": addRmCcrRoleForClientSetup(),
    };
}

/**
 * @param {ReturnType<typeof setup>} data Test data from setup.
 */
export default function (data) {
    runLookUpOnUsername(data.runLookUpOnUsername);
    runLookUpOnIdportenEmail();
    runAddRemoveCcrRoleForClient(data.addRmCcrRoleForClient);
}
