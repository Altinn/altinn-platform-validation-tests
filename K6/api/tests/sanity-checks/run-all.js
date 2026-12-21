import backendsReturn401 from "./backends-return-401.js";
import runTokenGenerators, { setup } from "./token-generators.js";

export { handleSummary } from "../../../summary.js";

export { setup };

/**
 * Runs the folder's only test, so every folder has the same entry point. A second
 * test in here goes in the list below.
 *
 */
export default async function () {
    await runTokenGenerators();
    backendsReturn401();
}
