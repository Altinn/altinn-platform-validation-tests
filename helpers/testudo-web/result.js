// The result: the status line, the table or JSON, errors, and Copy and
// Download. An organization in the table opens to the roles in it, as cards.
// Data from Register is written with textContent, never as HTML.

import { tableColumns } from "./columns.js";
import { parseCSV } from "./csv.js";
import { copyable, element, linkButton } from "./dom.js";
import { renderRoles } from "./roles.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const summaryBox = document.querySelector(".search-summary");
const summaryTags = document.getElementById("search-summary");
const staleNote = document.getElementById("stale-note");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// What the status line calls what was found, one and several: persons, dead
// persons, or organizations.
const foundNames = {
    persons: ["person", "personer"],
    dead: ["død person", "døde personer"],
    organizations: ["virksomhet", "virksomheter"],
};

// The last result, for Copy and Download.
let result = null;

// Gets the roles in an organization, for the role cards.
let findRoles = null;

/**
 * Wires up Copy and Download.
 *
 * @param {function(string, string): Promise<import("./roles.js").RoleOrganization[]>} rolesOf Gets the roles in an organization with an organization number in an environment, for the role cards.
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
 * @param {{mode: string, params: URLSearchParams}} search What was asked for.
 * @param {string} body The response, CSV or JSON as the format parameter says.
 */
export function showResult(search, body) {
    const isJSON = search.params.get("format") === "json";
    result = {
        body,
        type: isJSON ? "application/json" : "text/csv",
        filename: `${search.mode}-${search.params.get("env")}.${isJSON ? "json" : "csv"}`,
    };

    copyButton.disabled = downloadButton.disabled = false;

    const count = isJSON ? showJSON(body) : showTable(search, parseCSV(body));
    // Just the number, large, and what was found, as in "5 personer".
    const names = foundNames[search.params.has("dead") ? "dead" : search.mode];
    statusText.replaceChildren(element("span", "fs-3 fw-bold text-body me-2", String(count)), ` ${names[count === 1 ? 0 : 1]}`);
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
 * Shows what was searched for over the result, as tags.
 *
 * @param {string[]} parts The parts of the search, from currentSearch.
 */
export function showSummary(parts) {
    summaryTags.replaceChildren(...parts.map((part) => element("span", "badge text-bg-light border fw-normal", part)));
    summaryBox.hidden = false;
    setStale(false);
}

/**
 * Marks the summary and the result as out of date when the form says
 * something else than the search they are from.
 *
 * @param {boolean} stale Whether the form has changed since the search.
 */
export function setStale(stale) {
    summaryBox.classList.toggle("stale", stale);
    staleNote.hidden = !stale;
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
 * and Download have them.
 *
 * @param {{mode: string, params: URLSearchParams}} search What was asked for.
 * @param {string[][]} rows The rows, the header first.
 * @returns {number} The number of rows, without the header.
 */
function showTable(search, rows) {
    const [header = [], ...body] = rows;
    const orgnoColumn = search.mode === "organizations" ? header.indexOf("organizationIdentifier") : -1;
    const columns = tableColumns(header);
    const headRow = table.tHead.insertRow();
    if (orgnoColumn >= 0) {
        headRow.append(document.createElement("th"));
    }
    for (const column of columns) {
        const th = document.createElement("th");
        th.textContent = column.label;
        headRow.append(th);
    }
    // The cards look up in the environment the organizations were found in,
    // even if the form has changed since.
    const env = search.params.get("env");
    const openAll = search.params.has("orgno");
    for (const values of body) {
        const tr = table.tBodies[0].insertRow();
        if (orgnoColumn >= 0) {
            const organizationNumber = values[orgnoColumn];
            const toggle = rowToggle(tr, headRow.cells.length, `Roller i ${organizationNumber}`, (cell) => {
                cell.textContent = "Finner rollene…";
                showRoles(cell, organizationNumber, env);
            });
            tr.insertCell().append(toggle);
            if (openAll) {
                toggle.click();
            }
        }
        for (const column of columns) {
            const cell = tr.insertCell();
            // Roles come as e.g. daglig-leder.
            const value = values[column.columns[0]];
            if (column.identifier && value) {
                cell.append(copyable(value, column.label));
            } else {
                cell.textContent = column.role ? value.replaceAll("-", " ") : value;
            }
            cell.classList.toggle("font-monospace", Boolean(column.identifier));
        }
    }
    table.hidden = false;
    return body.length;
}

/**
 * Makes the button that opens a row to more about it, in a row below, and
 * closes it again. The whole row opens it too. The row below is filled the
 * first time it opens.
 *
 * @param {HTMLTableRowElement} tr The row.
 * @param {number} width The number of columns, for the row below.
 * @param {string} label What the button opens, for screen readers.
 * @param {function(HTMLTableCellElement): void} fill Fills the row below.
 * @returns {HTMLButtonElement} The button.
 */
function rowToggle(tr, width, label, fill) {
    // An arrow that turns down when the row is open.
    const button = linkButton("›", label);
    button.classList.add("row-toggle");
    button.setAttribute("aria-expanded", "false");
    let detailsRow = null;

    button.addEventListener("click", (event) => {
        // The click would reach the row too, which clicks the button.
        event.stopPropagation();
        const open = button.getAttribute("aria-expanded") !== "true";
        button.setAttribute("aria-expanded", String(open));
        tr.classList.toggle("open", open);
        if (detailsRow) {
            detailsRow.hidden = !open;
            return;
        }
        detailsRow = document.createElement("tr");
        detailsRow.className = "details-row";
        const cell = detailsRow.insertCell();
        cell.colSpan = width;
        tr.after(detailsRow);
        fill(cell);
    });
    tr.classList.add("expandable-row");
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
        cell.replaceChildren(element("span", "text-danger", `Kunne ikke finne rollene: ${err.message}`));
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
    // Revoked at once, the download can be cancelled in Firefox.
    setTimeout(() => URL.revokeObjectURL(link.href));
}
