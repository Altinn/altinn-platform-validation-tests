import runAccessListDelegationCheck from "./access-list-delegation-check.js";
import runAccessListPerson from "./access-list-person.js";

export { handleSummary } from "../../../../../summary.js";
export { setup } from "../commons.js";

/**
 * Runs the scheduled tests in this folder once, in one k6 run.
 *
 * access-list-service-owner-delegation.js is left out, since it fails until
 * Altinn/altinn-auth#4186 is fixed.
 *
 * @param {ReturnType<typeof import("../commons.js").setup>} data The test data read in setup.
 * @returns {void}
 */
export default function (data) {
    runAccessListDelegationCheck(data);
    runAccessListPerson(data);
}
