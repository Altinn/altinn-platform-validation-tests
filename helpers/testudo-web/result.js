// The result: the status line, the table, JSON or role cards, errors, and
// Copy and Download. Data from Register is written with textContent, never
// as HTML.

import { copyText } from "./clipboard.js";
import { parseCSV } from "./csv.js";
import { renderRoles, roleCount } from "./roles.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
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
    copyButton.addEventListener("click", () => copyText(result.body, "the result"));
    downloadButton.addEventListener("click", download);
    table.addEventListener("click", copyFromTable);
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
    if (!isJSON && count > 0) {
        statusText.textContent += ". Click a value or a column name to copy it.";
    }
    const asked = search.params.get("count");
    if (asked && count < Number(asked)) {
        statusText.textContent += ` (asked for ${asked}; rows with an empty column are left out)`;
    }
}

/**
 * Shows an error above the result.
 *
 * @param {string} message The message.
 * @param {string} level The color of the alert, warning or danger.
 * @param {string} [status] The new status line, if it should change.
 */
export function showError(message, level, status) {
    errorBox.dataset.color = level;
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
        const button = document.createElement("button");
        Object.assign(button, { type: "button", className: "column-copy", textContent: name, title: "Copy the column" });
        th.append(button);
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
 * Copies a value when a cell is clicked, and all the values of a column when
 * its name is clicked, one per line.
 *
 * @param {MouseEvent} event The click.
 */
function copyFromTable(event) {
    const target = /** @type {HTMLElement} */ (event.target);
    const columnButton = target.closest(".column-copy");
    if (columnButton) {
        const index = /** @type {HTMLTableCellElement} */ (columnButton.parentElement).cellIndex;
        const values = [...table.tBodies[0].rows].map((row) => row.cells[index].textContent);
        copyText(values.join("\n"), `${values.length} values of ${columnButton.textContent}`);
        return;
    }
    const cell = target.closest("td");
    if (cell && cell.textContent !== "") {
        copyText(cell.textContent, cell.textContent);
        cell.classList.remove("copied");
        void cell.offsetWidth;
        cell.classList.add("copied");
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
