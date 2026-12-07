// The testudo page: finds test persons and organizations with testudo serve.
// This file starts the page and runs a search. The other files each do one
// part:
//
//   api.js      talks to testudo serve, at the address in config.json
//   form.js     the form: its choices, the fields that apply, the query
//               parameters it gives, and keeping it for the next visit
//   command.js  the testudo command that does the same as the form
//   result.js   the result: the table or JSON, errors, Copy and Download
//   detail.js   the detail panel: everything about one row, looked up again
//   csv.js      parses the CSV from testudo serve
//   clipboard.js copies text, and says so in a toast

import { errorMessage, findParties, getOptions, readApiUrl } from "./api.js";
import { setUpDetail } from "./detail.js";
import { applyPreset, currentSearch, setBusy, setUpForm } from "./form.js";
import { clearResult, setUpResult, showError, showResult, showSearching } from "./result.js";

init();

/**
 * Reads the address of testudo serve, builds the form from GET /options,
 * and wires up the form and the result.
 */
async function init() {
    let options;
    try {
        await readApiUrl();
        options = await getOptions();
    } catch (err) {
        showError(`Could not load the form: ${err.message}`, "danger");
        return;
    }
    const fromLink = setUpForm(options, find);
    setUpResult();
    setUpDetail();
    for (const button of document.querySelectorAll(".presets button")) {
        const preset = /** @type {HTMLButtonElement} */ (button).dataset;
        button.addEventListener("click", () => {
            applyPreset({ mode: preset.mode, count: preset.count, unitType: preset.unitType });
            find();
        });
    }
    if (fromLink) {
        find();
    }
}

/**
 * Calls the endpoint with what the form asks for, and shows the result.
 */
async function find() {
    const search = currentSearch();
    clearResult();
    setBusy(true);
    showSearching();
    const started = performance.now();
    try {
        const response = await findParties(search.endpoint, search.params);
        const body = await response.text();
        const seconds = ((performance.now() - started) / 1000).toFixed(1);
        if (response.ok) {
            showResult(search, body, seconds);
        } else {
            const level = response.status === 404 ? "warning" : "danger";
            showError(errorMessage(body), level, `${response.status} after ${seconds} s`);
        }
    } catch (err) {
        showError(`The request failed: ${err.message}`, "danger", "Failed");
    } finally {
        setBusy(false);
    }
}
