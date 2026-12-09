// The testudo page: finds test persons and organizations, and the roles in
// the organizations, with testudo serve. This file starts the page and runs a
// search. The other files each do one part:
//
//   api.js      talks to testudo serve, at the address in config.json
//   form.js     the form: its choices, the fields that apply, and the query
//               parameters it gives
//   command.js  the testudo command that does the same as the form
//   dom.js      makes elements, and values with a copy button
//   result.js   the result: the table or JSON, the roles in an organization
//               when its row is opened, errors, Copy and Download
//   roles.js    the roles in organizations as cards
//   csv.js      parses the CSV from testudo serve
//   special.js  the Spesial-caser tab, with the cases in special-cases.js
//
// The navbar chooses what to find, and the address says which, e.g.
// #organizations. ?orgno=310343013&env=tt02 in the address finds those
// organizations, with the roles in them, when the page opens, so a link can
// be shared.

import { errorMessage, findParties, getOptions, readApiUrl } from "./api.js";
import { currentSearch, isSearchMode, setBusy, setOrganizationNumbers, setUpForm } from "./form.js";
import { clearResult, setStale, setUpResult, showError, showResult, showSearching, showSummary } from "./result.js";
import { renderSpecialCases } from "./special.js";

// The last search, as searchKey gives it, or null before the first.
let lastSearch = null;

/**
 * Gives what tells two searches apart: what is searched for, and how.
 *
 * @param {{mode: string, params: URLSearchParams}} search The search.
 * @returns {string} The key.
 */
function searchKey(search) {
    return `${search.mode}?${search.params}`;
}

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
        showError(`Kunne ikke laste skjemaet: ${err.message}`, "danger");
        return;
    }
    setUpForm(options, find);
    setUpResult(rolesOf);
    // Spesial-caser shows the test data for the chosen environment.
    const specialCases = document.getElementById("special-cases");
    const env = document.getElementById("env");
    renderSpecialCases(specialCases, env.value);
    env.addEventListener("change", () => renderSpecialCases(specialCases, env.value));

    // The result is marked as out of date when the form, the environment or
    // the tab no longer says what it was searched with. The tabs change after
    // their click handlers, so the check waits a moment.
    const checkStale = () => setTimeout(() => {
        if (lastSearch !== null && isSearchMode()) {
            setStale(searchKey(currentSearch()) !== lastSearch);
        }
    });
    document.getElementById("find-form").addEventListener("input", checkStale);
    document.getElementById("find-form").addEventListener("change", checkStale);
    env.addEventListener("change", checkStale);
    for (const link of document.querySelectorAll("a[data-mode]")) {
        link.addEventListener("click", checkStale);
    }
    window.addEventListener("popstate", checkStale);

    const linked = new URLSearchParams(location.search);
    if (linked.get("orgno")) {
        setOrganizationNumbers(linked.get("orgno"), linked.get("env"));
        await find();
    }
}

/**
 * Gets the roles in an organization, for the role cards.
 *
 * @param {string} organizationNumber The organization number.
 * @param {string} env The environment of the search the cards show.
 * @returns {Promise<import("./roles.js").RoleOrganization[]>} The organization with its role groups, from GET /find/roles.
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
 * Puts what was searched for in the address, e.g. #persons, and for
 * organizations found by organization number the numbers and environment
 * too, so the link shows the same organizations and roles.
 *
 * @param {{mode: string, params: URLSearchParams}} search What was asked for.
 */
function updateAddress(search) {
    const url = new URL(location.href);
    url.hash = search.mode;
    url.search = "";
    if (search.params.has("orgno")) {
        const query = new URLSearchParams({ orgno: search.params.get("orgno") ?? "", env: search.params.get("env") ?? "" });
        // Commas are allowed in a query, and the link is easier to read with them.
        url.search = query.toString().replaceAll("%2C", ",");
    }
    history.replaceState(null, "", url);
}

/**
 * Calls the endpoint with what the form asks for, and shows the result.
 */
async function find() {
    const search = currentSearch();
    lastSearch = searchKey(search);
    clearResult();
    showSummary(search.summary);
    setBusy(true);
    showSearching();
    updateAddress(search);
    const started = performance.now();
    try {
        const response = await findParties(search.endpoint, search.params);
        const body = await response.text();
        const seconds = ((performance.now() - started) / 1000).toFixed(1);
        if (response.ok) {
            showResult(search, body);
        } else {
            const level = response.status === 404 ? "warning" : "danger";
            showError(errorMessage(body), level, `${response.status} etter ${seconds} s`);
        }
    } catch (err) {
        showError(`Forespørselen feilet: ${err.message}`, "danger", "Feilet");
    } finally {
        setBusy(false);
    }
}
