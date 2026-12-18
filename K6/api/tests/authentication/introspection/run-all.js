import { setup } from "./commons.js";
import runIntrospectToken from "./introspect-token.js";

export { handleSummary } from "../../../../summary.js";

export { setup };

/**
 * Runs the folder's only test, so every folder has the same entry point. A second
 * test in here goes in the list below.
 */
export default function () {
    runIntrospectToken();
}
