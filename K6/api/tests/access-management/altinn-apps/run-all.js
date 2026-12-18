import runInstanceDelegationCheck, { setup } from "./instance-delegation-check.js";

export { handleSummary } from "../../../../summary.js";

export { setup };

/**
 * Runs the folder's only test, so every folder has the same entry point. A second
 * test in here goes in the list below.
 *
 */
export default function () {
    runInstanceDelegationCheck();
}
