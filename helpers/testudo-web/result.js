// The result: the status line, the table or JSON, errors, and Copy and
// Download. An organization in the table opens to the roles in it, as cards.
// Data from Register is written with textContent, never as HTML.

import { tableColumns } from "./columns.js";
import { parseCSV } from "./csv.js";
import { icon } from "./icons.js";
import { renderRoles } from "./roles.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// What the status line calls what was found, one and several: persons,
// verges, persons with a verge, or organizations.
const foundNames = {
    persons: ["person", "personer"],
    is: ["verge", "verger"],
    has: ["person med verge", "personer med verge"],
    organizations: ["virksomhet", "virksomheter"],
};

// The last result, for Copy and Download.
let result = null;

// Gets the roles in an organization, for the role cards.
let findRoles = null;

/**
 * Wires up Copy and Download.
 *
 * @param {function(string, string): Promise<object[]>} rolesOf Gets the roles in an organization with an organization number in an environment, for the role cards.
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
export function showSearching(message = "Søker i Tenor og slår opp treffene i Register…") {
    statusText.textContent = message;
}

/**
 * Shows the result of a search, and keeps it for Copy and Download.
 *
 * @param {{mode: string, params: URLSearchParams, vergeRelation: string}} search What was asked for.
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

    const count = isJSON ? showJSON(body) : showTable(search, parseCSV(body));
    const names = foundNames[search.vergeRelation || search.mode];
    statusText.textContent = `${count} ${names[count === 1 ? 0 : 1]} på ${seconds} s`;
    const asked = search.params.get("count");
    if (asked && count < Number(asked)) {
        statusText.textContent += ` (ba om ${asked}; rader med en tom kolonne er utelatt)`;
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
    errorBox.hidden = table.hidden = raw.hidden = true;
    table.tHead.replaceChildren();
    table.tBodies[0].replaceChildren();
    raw.textContent = "";
}

/**
 * Shows the CSV rows as a table, with the page's names for the columns. An
 * organization opens to the roles in it when its row is clicked; found by
 * organization number, they are all open from the start. That needs the
 * organizationIdentifier column. Columns for export only are left out; Copy
 * and Download have them. When verges were found, the verge and the ward
 * are a column each.
 *
 * @param {{mode: string, params: URLSearchParams, vergeRelation: string}} search What was asked for.
 * @param {string[][]} rows The rows, the header first.
 * @returns {number} The number of rows, without the header.
 */
function showTable(search, rows) {
    const [header = [], ...body] = rows;
    const orgnoColumn = search.mode === "organizations" ? header.indexOf("organizationIdentifier") : -1;
    const columns = tableColumns(search.mode, header, Boolean(search.vergeRelation));
    const headRow = table.tHead.insertRow();
    if (orgnoColumn >= 0) {
        headRow.append(document.createElement("th"));
    }
    for (const column of columns) {
        const th = document.createElement("th");
        if (column.icon) {
            th.append(icon(column.icon), " ");
        }
        th.append(column.label);
        headRow.append(th);
    }
    // The cards look up in the environment the organizations were found in,
    // even if the form has changed since.
    const env = search.params.get("env");
    const openAll = search.params.has("orgno");
    for (const values of body) {
        const tr = table.tBodies[0].insertRow();
        if (orgnoColumn >= 0) {
            const toggle = rolesToggle(tr, values[orgnoColumn], headRow.cells.length, env);
            tr.insertCell().append(toggle);
            if (openAll) {
                toggle.click();
            }
        }
        for (const column of columns) {
            tr.insertCell().textContent = column.columns.map((i) => values[i]).filter(Boolean).join(", ");
        }
    }
    table.hidden = false;
    return body.length;
}

/**
 * Makes the button that opens an organization's row to the roles in it, and
 * closes it again. The whole row opens it too. The roles are looked up the
 * first time it opens.
 *
 * @param {HTMLTableRowElement} tr The organization's row.
 * @param {string} organizationNumber The organization number.
 * @param {number} width The number of columns, for the row with the roles.
 * @param {string} env The environment the organization was found in.
 * @returns {HTMLButtonElement} The button.
 */
function rolesToggle(tr, organizationNumber, width, env) {
    const button = document.createElement("button");
    Object.assign(button, { type: "button", className: "btn btn-link btn-sm p-0 roles-toggle", textContent: "▸" });
    button.setAttribute("aria-expanded", "false");
    button.setAttribute("aria-label", `Roller i ${organizationNumber}`);
    let rolesRow = null;

    button.addEventListener("click", (event) => {
        // The click would reach the row too, which clicks the button.
        event.stopPropagation();
        const open = button.getAttribute("aria-expanded") !== "true";
        button.setAttribute("aria-expanded", String(open));
        button.textContent = open ? "▾" : "▸";
        if (rolesRow) {
            rolesRow.hidden = !open;
            return;
        }
        rolesRow = document.createElement("tr");
        rolesRow.className = "roles-row";
        const cell = rolesRow.insertCell();
        cell.colSpan = width;
        cell.textContent = "Finner rollene…";
        tr.after(rolesRow);
        showRoles(cell, organizationNumber, env);
    });
    tr.classList.add("organization-row");
    tr.addEventListener("click", () => {
        // Selecting text in the row should not open it.
        if (!getSelection()?.toString()) {
            button.click();
        }
    });
    return button;
}

/**
 * Looks up the roles in an organization and shows them as cards.
 *
 * @param {HTMLTableCellElement} cell Where the cards go.
 * @param {string} organizationNumber The organization number.
 * @param {string} env The environment the organization was found in.
 */
async function showRoles(cell, organizationNumber, env) {
    try {
        const organizations = await findRoles(organizationNumber, env);
        cell.replaceChildren(renderRoles(organizations, (number) => findRoles(number, env)));
    } catch (err) {
        cell.replaceChildren();
        cell.append(Object.assign(document.createElement("span"), {
            className: "text-danger",
            textContent: `Kunne ikke finne rollene: ${err.message}`,
        }));
    }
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
        copyButton.textContent = "Kopiert";
        setTimeout(() => copyButton.textContent = "Kopier", 1500);
    } catch (err) {
        showError(`Kunne ikke kopiere: ${err.message}`, "warning");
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
