// The testudo page: finds test persons and organizations, and the roles in
// organizations, with testudo serve. This file starts the page and runs a
// search. The other files each do one part:
//
//   api.js      talks to testudo serve, at the address in config.json
//   form.js     the form: its choices, the fields that apply, the query
//               parameters it gives, and keeping it for the next visit
//   command.js  the testudo command that does the same as the form
//   result.js   the result: the table, JSON or role cards, errors, Copy and
//               Download
//   roles.js    the roles in organizations as cards
//   csv.js      parses the CSV from testudo serve
//   clipboard.js copies text, and says so in a toast
//
// The navbar chooses what to find, and the address says which, e.g. #roles.
// The address also has the search, e.g. ?orgno=310343013&env=tt02#roles, and
// a link to it runs the same search when the page opens.

import { errorMessage, findParties, getOptions, readApiUrl } from "./api.js";
import { parseCSV } from "./csv.js";
import { applyPreset, currentEnv, currentSearch, setBusy, setRoleOrganizations, setUpForm } from "./form.js";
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
    setUpResult(rolesOf);
    document.getElementById("random-organization").addEventListener("click", findRandomOrganization);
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
 * Gets the roles in an organization, for the role cards.
 *
 * @param {string} organizationNumber The organization number.
 * @param {string} env The environment of the search the cards show.
 * @returns {Promise<object[]>} The organization with its role groups, from GET /find/roles.
 */
async function rolesOf(organizationNumber, env) {
    const params = new URLSearchParams({ env, orgno: organizationNumber, format: "json" });
    const response = await findParties("/find/roles", params);
    const body = await response.text();
    if (!response.ok) {
        throw new Error(errorMessage(body));
    }
    return JSON.parse(body);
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

/**
 * Picks a random AS that exists in Register for the chosen environment, puts
 * it in the roles form and shows its roles.
 */
async function findRandomOrganization() {
    clearResult();
    setBusy(true);
    showSearching("Picking a random organization…");
    let organizationNumber;
    try {
        const params = new URLSearchParams({ env: currentEnv(), count: "1", format: "csv", columns: "organizationIdentifier" });
        const response = await findParties("/find/organizations", params);
        const body = await response.text();
        if (!response.ok) {
            showError(errorMessage(body), "danger", `${response.status} when picking an organization`);
            return;
        }
        organizationNumber = parseCSV(body)[1]?.[0];
    } catch (err) {
        showError(`The request failed: ${err.message}`, "danger", "Failed");
        return;
    } finally {
        setBusy(false);
    }
    if (!organizationNumber) {
        showError("Found no organization to pick.", "warning", "No organization");
        return;
    }
    setRoleOrganizations(organizationNumber);
    await find();
}
