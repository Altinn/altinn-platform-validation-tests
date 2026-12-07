// The detail panel: everything testudo serve knows about one row of the
// table, looked up again as JSON by its identifier. Data from Register and
// Tenor is written with textContent, never as HTML.

import { errorMessage, findParties } from "./api.js";
import { copyText } from "./clipboard.js";
import { commandLine } from "./command.js";

const dialog = /** @type {HTMLDialogElement} */ (document.getElementById("detail"));
const title = document.getElementById("detail-title");
const subtitle = document.getElementById("detail-subtitle");
const body = document.getElementById("detail-body");
const command = document.getElementById("detail-command");
const copyJSONButton = /** @type {HTMLButtonElement} */ (document.getElementById("detail-copy-json"));

/**
 * @typedef {{[name: string]: unknown}} Party A party as testudo serve gives it in JSON.
 */

// The party shown, for Copy JSON, and the number of the last lookup, so an
// answer that comes after another row was opened is not shown.
/** @type {Party | null} */
let party = null;
let lookup = 0;

/**
 * Wires up the panel: closing it, and copying from it.
 */
export function setUpDetail() {
    document.getElementById("detail-close").addEventListener("click", () => dialog.close());
    // A click on the backdrop is a click on the dialog itself.
    dialog.addEventListener("click", (event) => {
        if (event.target === dialog) {
            dialog.close();
        }
    });
    copyJSONButton.addEventListener("click", () => copyText(JSON.stringify(party, null, 2), "the JSON"));
    document.getElementById("detail-copy-command").addEventListener("click", () => copyText(command.textContent, "the command"));
    body.addEventListener("click", (event) => {
        const value = /** @type {HTMLElement} */ (event.target).closest(".copy-value");
        if (value) {
            copyText(value.textContent, value.textContent);
        }
    });
}

/**
 * Opens the panel for a row of the table, and looks the party up.
 *
 * @param {{mode: string, params: URLSearchParams}} search The search the row is from.
 * @param {{[column: string]: string}} row The values of the row, by column.
 */
export async function openDetail(search, row) {
    const isPerson = search.mode === "persons";
    const idColumn = isPerson ? "personIdentifier" : "organizationIdentifier";
    const id = row[idColumn];
    title.textContent = row.displayName || id || "Details";
    subtitle.textContent = id ?? "";
    party = null;
    copyJSONButton.disabled = true;
    command.parentElement.hidden = !id;
    body.replaceChildren(section("In the table", Object.entries(row)));
    dialog.showModal();
    if (!id) {
        body.prepend(note(`Add the column ${idColumn} to see everything about it.`, "info"));
        return;
    }

    const params = new URLSearchParams({ env: search.params.get("env") });
    if (isPerson) {
        params.set("count", "1");
        params.set("kql", `id:${id}`);
    } else {
        params.set("orgno", id);
        for (const role of search.params.getAll("person-role")) {
            params.append("person-role", role);
        }
    }
    params.set("format", "json");
    command.textContent = commandLine(isPerson ? "find persons" : "find organizations", params);

    const loading = note("Looking it up…", "info");
    body.prepend(loading);
    const thisLookup = ++lookup;
    try {
        const response = await findParties(isPerson ? "/find/persons" : "/find/organizations", params);
        const text = await response.text();
        if (thisLookup !== lookup) {
            return;
        }
        if (!response.ok) {
            loading.replaceWith(note(errorMessage(text), "warning"));
            return;
        }
        const [found] = JSON.parse(text);
        if (!found) {
            loading.replaceWith(note("Not found when looked up again.", "warning"));
            return;
        }
        party = found;
        copyJSONButton.disabled = false;
        showParty(found, row);
    } catch (err) {
        if (thisLookup === lookup) {
            loading.replaceWith(note(`The lookup failed: ${err.message}`, "danger"));
        }
    }
}

/**
 * Shows a party: its fields, the person of an organization, what Tenor has,
 * and the row of the table folded.
 *
 * @param {Party} found The party.
 * @param {{[column: string]: string}} row The values of the row, by column.
 */
function showParty(found, row) {
    const { kildedata, person, ...fields } = found;
    const parts = [section("Register", Object.entries(fields).map(([name, value]) => [name, describe(value)]))];
    if (person && typeof person === "object") {
        const { kildedata: personKildedata, ...personFields } = /** @type {Party} */ (person);
        const name = found.personRole ? `Person, ${found.personRole}` : "Person";
        parts.push(section(name, Object.entries(personFields).map(([key, value]) => [key, describe(value)])));
        if (personKildedata) {
            parts.push(folded("The person in Tenor", raw(personKildedata)));
        }
    }
    if (kildedata) {
        parts.push(folded("Tenor", raw(kildedata)));
    }
    parts.push(folded("In the table", section("", Object.entries(row))));
    body.replaceChildren(...parts);
}

/**
 * Writes a value on one line: an object of plain values as them joined, such
 * as an address, and anything else as JSON.
 *
 * @param {unknown} value The value.
 * @returns {string} The value as text.
 */
function describe(value) {
    if (value === null || value === undefined) {
        return "";
    }
    if (typeof value !== "object") {
        return String(value);
    }
    const values = Object.values(value);
    if (!Array.isArray(value) && values.every((v) => v === null || typeof v !== "object")) {
        return values.filter((v) => v !== null && v !== "").join(", ");
    }
    return JSON.stringify(value);
}

/**
 * Makes a section with a heading and a list of names and values. Each value
 * that is not empty is a button that copies it.
 *
 * @param {string} heading The heading, or empty for none.
 * @param {[string, string][]} entries The names and values.
 * @returns {HTMLElement} The section.
 */
function section(heading, entries) {
    const element = document.createElement("section");
    if (heading) {
        const h3 = document.createElement("h3");
        Object.assign(h3, { className: "ds-heading", textContent: heading });
        h3.dataset.size = "2xs";
        element.append(h3);
    }
    const list = document.createElement("dl");
    for (const [name, value] of entries) {
        const dt = document.createElement("dt");
        dt.textContent = name;
        const dd = document.createElement("dd");
        if (value === "") {
            dd.textContent = "–";
            dd.className = "subtle";
        } else {
            const button = document.createElement("button");
            Object.assign(button, { type: "button", className: "copy-value monospace", textContent: value, title: "Copy" });
            dd.append(button);
        }
        list.append(dt, dd);
    }
    element.append(list);
    return element;
}

/**
 * Makes a folded section.
 *
 * @param {string} summary What it holds.
 * @param {HTMLElement} content The content.
 * @returns {HTMLElement} The section.
 */
function folded(summary, content) {
    const details = document.createElement("details");
    details.className = "ds-details";
    const summaryElement = document.createElement("summary");
    summaryElement.textContent = summary;
    const inner = document.createElement("div");
    inner.append(content);
    details.append(summaryElement, inner);
    return details;
}

/**
 * Shows a value as indented JSON.
 *
 * @param {unknown} value The value.
 * @returns {HTMLPreElement} The JSON.
 */
function raw(value) {
    const pre = document.createElement("pre");
    pre.className = "raw monospace";
    pre.textContent = JSON.stringify(value, null, 2);
    return pre;
}

/**
 * Makes a note in the panel.
 *
 * @param {string} message The message.
 * @param {string} level The color of the alert: info, warning or danger.
 * @returns {HTMLDivElement} The note.
 */
function note(message, level) {
    const div = document.createElement("div");
    Object.assign(div, { className: "ds-alert", textContent: message });
    div.dataset.color = level;
    div.dataset.size = "sm";
    return div;
}
