// The result: the status line, the table, JSON or role cards, errors, the
// notice that testudo serve is starting, and Copy and Download. Data from
// Register is written with textContent, never as HTML.

import { parseCSV } from "./csv.js";
import { renderRoles, roleCount } from "./roles.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const startingNotice = document.getElementById("starting");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const rolesView = document.getElementById("roles-view");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// The last result, for Copy and Download.
let result = null;

// Gets the roles in an organization, for the role cards.
let findRoles = null;

/**
 * Wires up Copy and Download.
 *
 * @param {function(string, string): Promise<object[]>} rolesOf Gets the roles in an organization with an organization number in an environment, to show who leads an organization that holds a role.
 */
export function setUpResult(rolesOf) {
    findRoles = rolesOf;
    copyButton.addEventListener("click", copy);
    downloadButton.addEventListener("click", download);
}

/**
 * Shows that a search is running.
 *
 * @param {string} [message] What is being done.
 */
export function showSearching(message = "Searching Tenor and looking the hits up in Register…") {
    statusText.textContent = message;
}

/**
 * Shows or hides the notice that testudo serve is starting, which a request
 * waits for.
 *
 * @param {boolean} starting Whether it is starting.
 */
export function showStarting(starting) {
    startingNotice.hidden = !starting;
}

/**
 * Shows the result of a search, and keeps it for Copy and Download.
 *
 * @param {{mode: string, params: URLSearchParams}} search What was asked for.
 * @param {string} body The response, CSV or JSON as the format parameter says.
 * @param {string} seconds How long the search took.
 */
export function showResult(search, body, seconds) {
    const isJSON = search.params.get("format") === "json";
    result = {
        body,
        type: isJSON ? "application/json" : "text/csv",
        filename: `${search.mode}-${search.params.get("env")}.${isJSON ? "json" : "csv"}`,
    };

    copyButton.disabled = downloadButton.disabled = false;

    if (search.mode === "roles") {
        const organizations = JSON.parse(body);
        // The cards look up in the environment they were found in, even if
        // the form has changed since.
        const env = search.params.get("env");
        rolesView.replaceChildren(renderRoles(organizations, (organizationNumber) => findRoles(organizationNumber, env)));
        rolesView.hidden = false;
        const unit = organizations.length === 1 ? "organization" : "organizations";
        statusText.textContent = `${roleCount(organizations)} roles in ${organizations.length} ${unit} in ${seconds} s`;
        return;
    }

    const count = isJSON ? showJSON(body) : showTable(parseCSV(body));
    statusText.textContent = `${count} ${search.mode} in ${seconds} s`;
    const asked = search.params.get("count");
    if (asked && count < Number(asked)) {
        statusText.textContent += ` (asked for ${asked}; rows with an empty column are left out)`;
    }
}

/**
 * Shows an error above the result.
 *
 * @param {string} message The message.
 * @param {string} level A Bootstrap alert level, warning or danger.
 * @param {string} [status] The new status line, if it should change.
 */
export function showError(message, level, status) {
    errorBox.className = `alert alert-${level} m-3`;
    errorBox.textContent = message;
    errorBox.hidden = false;
    if (status !== undefined) {
        statusText.textContent = status;
    }
}

/**
 * Removes the last result and error.
 */
export function clearResult() {
    result = null;
    copyButton.disabled = downloadButton.disabled = true;
    errorBox.hidden = table.hidden = raw.hidden = rolesView.hidden = true;
    table.tHead.replaceChildren();
    table.tBodies[0].replaceChildren();
    raw.textContent = "";
    rolesView.replaceChildren();
}

/**
 * Shows the CSV rows as a table.
 *
 * @param {string[][]} rows The rows, the header first.
 * @returns {number} The number of rows, without the header.
 */
function showTable(rows) {
    const [header = [], ...body] = rows;
    const headRow = table.tHead.insertRow();
    for (const name of header) {
        const th = document.createElement("th");
        th.textContent = name;
        headRow.append(th);
    }
    for (const values of body) {
        const tr = table.tBodies[0].insertRow();
        for (const value of values) {
            tr.insertCell().textContent = value;
        }
    }
    table.hidden = false;
    return body.length;
}

/**
 * Shows the JSON indented.
 *
 * @param {string} body The JSON, a list of parties.
 * @returns {number} The number of parties.
 */
function showJSON(body) {
    const parties = JSON.parse(body);
    raw.textContent = JSON.stringify(parties, null, 2);
    raw.hidden = false;
    return parties.length;
}

/**
 * Copies the last result to the clipboard.
 */
async function copy() {
    try {
        await navigator.clipboard.writeText(result.body);
        copyButton.textContent = "Copied";
        setTimeout(() => copyButton.textContent = "Copy", 1500);
    } catch (err) {
        showError(`Could not copy: ${err.message}`, "warning");
    }
}

/**
 * Downloads the last result as a file.
 */
function download() {
    const link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([result.body], { type: result.type }));
    link.download = result.filename;
    link.click();
    URL.revokeObjectURL(link.href);
}
