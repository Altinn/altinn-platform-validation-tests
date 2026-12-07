// The result: the status line, the table or JSON, errors, and Copy and
// Download. Data from Register is written with textContent, never as HTML.

import { copyText } from "./clipboard.js";
import { parseCSV } from "./csv.js";
import { openDetail } from "./detail.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// The last result, for Copy and Download.
let result = null;

/**
 * Wires up Copy and Download.
 */
export function setUpResult() {
    copyButton.addEventListener("click", () => copyText(result.body, "the result"));
    downloadButton.addEventListener("click", download);
    table.addEventListener("click", copyFromTable);
}

/**
 * Shows that a search is running.
 */
export function showSearching() {
    statusText.textContent = "Searching Tenor and looking the hits up in Register…";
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
        search,
        body,
        type: isJSON ? "application/json" : "text/csv",
        filename: `${search.mode}-${search.params.get("env")}.${isJSON ? "json" : "csv"}`,
    };

    const count = isJSON ? showJSON(body) : showTable(parseCSV(body));
    statusText.textContent = `${count} ${search.mode} in ${seconds} s`;
    if (!isJSON && count > 0) {
        statusText.textContent += ". Click a value or a column name to copy it, or › to see everything about a row.";
    }
    const asked = search.params.get("count");
    if (asked && count < Number(asked)) {
        statusText.textContent += ` (asked for ${asked}; rows with an empty column are left out)`;
    }
    copyButton.disabled = downloadButton.disabled = false;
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
    errorBox.hidden = table.hidden = raw.hidden = true;
    table.tHead.replaceChildren();
    table.tBodies[0].replaceChildren();
    raw.textContent = "";
}

/**
 * Shows the CSV rows as a table, with a button first in each row that opens
 * the detail panel.
 *
 * @param {string[][]} rows The rows, the header first.
 * @returns {number} The number of rows, without the header.
 */
function showTable(rows) {
    const [header = [], ...body] = rows;
    const headRow = table.tHead.insertRow();
    const detailHeader = document.createElement("th");
    detailHeader.append(Object.assign(document.createElement("span"), { className: "ds-sr-only", textContent: "Details" }));
    headRow.append(detailHeader);
    for (const name of header) {
        const th = document.createElement("th");
        const button = document.createElement("button");
        Object.assign(button, { type: "button", className: "column-copy", textContent: name, title: "Copy the column" });
        th.append(button);
        headRow.append(th);
    }
    for (const values of body) {
        const tr = table.tBodies[0].insertRow();
        const open = document.createElement("button");
        Object.assign(open, { type: "button", className: "detail-open", textContent: "›", title: "See everything about it" });
        open.ariaLabel = `See everything about ${values[header.indexOf("displayName")] || values[0]}`;
        const openCell = tr.insertCell();
        openCell.className = "detail-cell";
        openCell.append(open);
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
 * its name is clicked, one per line. The button first in a row opens the
 * detail panel.
 *
 * @param {MouseEvent} event The click.
 */
function copyFromTable(event) {
    const target = /** @type {HTMLElement} */ (event.target);
    const openButton = target.closest(".detail-open");
    if (openButton) {
        const names = [...table.tHead.rows[0].cells].slice(1).map((th) => th.textContent);
        const cells = [...openButton.closest("tr").cells].slice(1);
        openDetail(result.search, Object.fromEntries(names.map((name, i) => [name, cells[i].textContent])));
        return;
    }
    const columnButton = target.closest(".column-copy");
    if (columnButton) {
        const index = /** @type {HTMLTableCellElement} */ (columnButton.parentElement).cellIndex;
        const values = [...table.tBodies[0].rows].map((row) => row.cells[index].textContent);
        copyText(values.join("\n"), `${values.length} values of ${columnButton.textContent}`);
        return;
    }
    const cell = target.closest("td");
    if (cell && !cell.classList.contains("detail-cell") && cell.textContent !== "") {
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
