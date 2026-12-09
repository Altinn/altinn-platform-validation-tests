// The result: the status line, the table or JSON, errors, and Copy and
// Download. An organization in the table opens to the roles in it, as cards,
// and a verge to links to the vergemål in Altinn.
// Data from Register is written with textContent, never as HTML.

import { tableColumns } from "./columns.js";
import { parseCSV } from "./csv.js";
import { icon } from "./icons.js";
import { guardianshipLinks } from "./links.js";
import { copyButton as copyValueButton, renderRoles } from "./roles.js";

const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const summaryBox = document.querySelector(".search-summary");
const summaryTags = document.getElementById("search-summary");
const staleNote = document.getElementById("stale-note");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// What the status line calls what was found, one and several: persons,
// verges, persons with a verge, or organizations.
const foundNames = {
    persons: ["person", "personer"],
    is: ["verge", "verger"],
    has: ["person med verge", "personer med verge"],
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
    // Just the number, large, and what was found, as in "5 verger".
    const names = foundNames[search.vergeRelation || (search.params.has("dead") ? "dead" : search.mode)];
    const number = Object.assign(document.createElement("span"), { className: "count", textContent: String(count) });
    statusText.replaceChildren(number, ` ${names[count === 1 ? 0 : 1]}`);
}

/**
 * Shows an error above the result.
 *
 * @param {string} message The message.
 * @param {string} level danger, or warning for something that is not an error, e.g. nothing found.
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
 * Shows what was searched for over the result, as tags.
 *
 * @param {string[]} parts The parts of the search, from currentSearch.
 */
export function showSummary(parts) {
    summaryTags.replaceChildren(...parts.map((part) => {
        const tag = document.createElement("span");
        tag.className = "ds-tag";
        tag.dataset.color = "neutral";
        tag.dataset.size = "sm";
        tag.textContent = part;
        return tag;
    }));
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
 * and Download have them. When verges were found, the verge and the ward
 * are a column each, and a row opens to links to the vergemål, which needs
 * the ward's party UUID.
 *
 * @param {{mode: string, params: URLSearchParams, vergeRelation: string}} search What was asked for.
 * @param {string[][]} rows The rows, the header first.
 * @returns {number} The number of rows, without the header.
 */
function showTable(search, rows) {
    const [header = [], ...body] = rows;
    const orgnoColumn = search.mode === "organizations" ? header.indexOf("organizationIdentifier") : -1;
    const verges = Boolean(search.vergeRelation) && header.includes("wardPartyUuid");
    const columns = tableColumns(search.mode, header, Boolean(search.vergeRelation));
    const headRow = table.tHead.insertRow();
    if (orgnoColumn >= 0 || verges) {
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
            const organizationNumber = values[orgnoColumn];
            const toggle = rowToggle(tr, headRow.cells.length, `Roller i ${organizationNumber}`, (cell) => {
                cell.textContent = "Finner rollene…";
                showRoles(cell, organizationNumber, env);
            });
            tr.insertCell().append(toggle);
            if (openAll) {
                toggle.click();
            }
        } else if (verges) {
            const pair = Object.fromEntries(header.map((name, i) => [name, values[i]]));
            const toggle = rowToggle(tr, headRow.cells.length, `Lenker for ${pair.personIdentifier}`, (cell) => {
                cell.append(guardianshipView(pair, env));
            });
            tr.insertCell().append(toggle);
        }
        for (const column of columns) {
            const cell = tr.insertCell();
            if (column.person) {
                cell.append(
                    Object.assign(document.createElement("span"), { className: "person-name", textContent: values[column.person.name] ?? "" }),
                    copyable(values[column.person.fnr] ?? "", `fødselsnummeret i ${column.label}`, "person-fnr"),
                );
            } else {
                // Roles come as e.g. daglig-leder.
                const value = values[column.columns[0]];
                if (column.identifier && value) {
                    cell.append(copyable(value, column.label));
                } else {
                    cell.textContent = column.role ? value.replaceAll("-", " ") : value;
                }
                cell.classList.toggle("mono", Boolean(column.identifier));
            }
        }
    }
    table.hidden = false;
    return body.length;
}

/**
 * Makes a value with a button that copies it, e.g. a fødselsnummer. The
 * button shows a check for a moment when it has copied, and does not open
 * the row it is in.
 *
 * @param {string} value The value.
 * @param {string} label What the value is, for screen readers.
 * @param {string} [className] More classes for the value.
 * @returns {HTMLElement} The value and the button.
 */
function copyable(value, label, className = "") {
    const box = document.createElement("span");
    box.className = `copyable ${className}`.trim();
    const text = Object.assign(document.createElement("span"), { textContent: value });
    const button = Object.assign(document.createElement("button"), { type: "button", className: "copy-button", title: "Kopier" });
    button.setAttribute("aria-label", `Kopier ${label}`);
    button.append(icon("copy"));
    button.addEventListener("click", async (event) => {
        event.stopPropagation();
        try {
            await navigator.clipboard.writeText(value);
            button.replaceChildren(icon("check"));
            button.classList.add("copied");
            button.title = "Kopiert";
        } catch {
            button.title = "Kunne ikke kopiere";
        }
        setTimeout(() => {
            button.replaceChildren(icon("copy"));
            button.classList.remove("copied");
            button.title = "Kopier";
        }, 1500);
    });
    box.append(text, button);
    return box;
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
    const button = document.createElement("button");
    Object.assign(button, { type: "button", className: "row-toggle" });
    // A chevron that turns down when the row is open.
    button.append(icon("chevron-right"));
    button.setAttribute("aria-expanded", "false");
    button.setAttribute("aria-label", label);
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
 * Makes the links to a vergemål in Altinn: one for the verge and one for the
 * ward, each with who to log in as.
 *
 * @param {{[column: string]: string}} pair The row, by testudo's column names.
 * @param {string} env The environment the pair was found in.
 * @returns {HTMLElement} The links.
 */
function guardianshipView(pair, env) {
    const links = guardianshipLinks(env, pair.wardPartyUuid);
    if (!links) {
        return Object.assign(document.createElement("span"), {
            className: "subtle",
            textContent: `Har ikke lenker til Altinn for ${env}.`,
        });
    }
    const row = document.createElement("div");
    row.className = "card-pair";
    row.append(
        guardianshipCard("Verge", "shield-check", pair.personIdentifier, pair.displayName, "Gå til vergemål i Altinn", links.verge),
        guardianshipCard("Har verge", "person", pair.wardPersonIdentifier, pair.wardDisplayName, "Gå til vergemål-fullmaktsoversikt", links.ward),
    );
    return row;
}

/**
 * Makes a card for one of the persons in a vergemål: who to log in as, and
 * the link.
 *
 * @param {string} title Verge or Har verge.
 * @param {string} iconName The icon, as in the column name.
 * @param {string} personIdentifier The person's fødselsnummer, to log in with.
 * @param {string} name The person's name.
 * @param {string} text The text of the link.
 * @param {string} href The link.
 * @returns {HTMLElement} The card.
 */
function guardianshipCard(title, iconName, personIdentifier, name, text, href) {
    const heading = document.createElement("p");
    heading.className = "overline";
    heading.append(icon(iconName), ` ${title}`);
    const who = Object.assign(document.createElement("p"), { className: "who", textContent: name ?? "" });
    const fnr = document.createElement("p");
    fnr.className = "small";
    fnr.append(Object.assign(document.createElement("span"), { className: "mono", textContent: personIdentifier ?? "" }));
    if (personIdentifier) {
        fnr.append(copyValueButton(personIdentifier, `fødselsnummeret til ${name ?? personIdentifier}`));
    }
    const link = Object.assign(document.createElement("a"), { className: "ds-link", href, target: "_blank", rel: "noopener noreferrer", textContent: `${text} ↗` });
    const hint = Object.assign(document.createElement("p"), { className: "hint", textContent: "Logg inn med dette fødselsnummeret." });

    const card = document.createElement("section");
    card.className = "ds-card";
    card.dataset.color = "neutral";
    card.append(heading, who, fnr, link, hint);
    return card;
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
            className: "error-text",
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
