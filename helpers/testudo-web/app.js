// The testudo page. It builds the form from GET /options, calls
// GET /find/persons or GET /find/organizations with the form as query
// parameters, and shows the result as a table, or as JSON. The API is
// testudo serve, served from elsewhere: config.json says where.

const form = document.getElementById("find-form");
const findButton = document.getElementById("find");
const jsonBox = document.getElementById("json");
const command = document.getElementById("command");
const statusText = document.getElementById("status");
const errorBox = document.getElementById("error");
const table = document.getElementById("table");
const raw = document.getElementById("raw");
const copyButton = document.getElementById("copy");
const downloadButton = document.getElementById("download");

// The address of testudo serve, from config.json, without a trailing slash.
let apiUrl = "";

// The last result, for Copy and Download.
let result = null;

init();

/**
 * Reads the API address, fills the form with the choices from GET /options
 * and wires up the events.
 */
async function init() {
    let options;
    try {
        apiUrl = await readApiUrl();
        const response = await callApi("/options");
        if (!response.ok) {
            throw new Error(`GET /options answered ${response.status}`);
        }
        options = await response.json();
    } catch (err) {
        showError(`Could not load the form: ${err.message}`, "danger");
        return;
    }

    fillSelect("env", options.environments, [options.defaultEnv]);
    fillSelect("unit-type", options.organizations.unitTypes, ["AS"]);
    fillSelect("person-role", options.organizations.personRoles, []);
    fillSelect("role", options.organizations.roles, []);
    fillColumns("persons", options.persons);
    fillColumns("organizations", options.organizations);

    form.addEventListener("input", update);
    form.addEventListener("change", update);
    form.addEventListener("submit", find);
    copyButton.addEventListener("click", copy);
    downloadButton.addEventListener("click", download);
    update();
}

/**
 * Reads the address of testudo serve from config.json, which is next to the
 * page. The deploy writes the address for the environment into it.
 *
 * @returns {Promise<string>} The address, without a trailing slash.
 */
async function readApiUrl() {
    const response = await fetch("config.json");
    if (!response.ok) {
        throw new Error(`config.json answered ${response.status}`);
    }
    const config = await response.json();
    return String(config.apiUrl || "").replace(/\/+$/, "");
}

/**
 * Sends a GET to testudo serve, and explains what to check when it cannot
 * be reached. The browser gives the same error when testudo serve is down
 * and when it does not allow this page, so both are named.
 *
 * @param {string} path The path and query, e.g. /options.
 * @returns {Promise<Response>} The response.
 */
async function callApi(path) {
    try {
        return await fetch(`${apiUrl}${path}`);
    } catch (err) {
        throw new Error(`Could not reach testudo serve at ${apiUrl} (${err.message}). ` +
            `Check that it is running, and that it was started with --cors-origin ${location.origin}.`);
    }
}

/**
 * Adds an option to the select for each value.
 *
 * @param {string} id The id of the select.
 * @param {string[]} values The values.
 * @param {string[]} selected The values that start selected.
 */
function fillSelect(id, values, selected) {
    const select = document.getElementById(id);
    for (const value of values) {
        select.add(new Option(value, value, false, selected.includes(value)));
    }
}

/**
 * Adds a checkbox for each column of a command, with its default columns
 * checked.
 *
 * @param {string} mode persons or organizations.
 * @param {{columns: string[], defaultColumns: string[]}} options The columns from GET /options.
 */
function fillColumns(mode, options) {
    const container = document.querySelector(`[data-columns="${mode}"]`);
    for (const name of options.columns) {
        const id = `${mode}-column-${name}`;
        const div = document.createElement("div");
        div.className = "form-check";
        const input = document.createElement("input");
        Object.assign(input, { id, type: "checkbox", name: "column", value: name, className: "form-check-input" });
        input.checked = options.defaultColumns.includes(name);
        const label = document.createElement("label");
        Object.assign(label, { htmlFor: id, className: "form-check-label", textContent: name });
        div.append(input, label);
        container.append(div);
    }
}

/**
 * Shows the fields for what is chosen, and the command that does the same.
 * A disabled field is left out of the form data, so only what is shown is
 * sent.
 */
function update() {
    const mode = form.elements.mode.value;
    for (const fieldset of form.querySelectorAll("fieldset[data-endpoint]")) {
        fieldset.disabled = fieldset.hidden = fieldset.id !== mode;
    }

    const by = form.elements.by.value;
    for (const fieldset of form.querySelectorAll("fieldset[data-by]")) {
        fieldset.disabled = fieldset.hidden = fieldset.dataset.by !== by;
    }
    // --orgno fetches one of each, and --count cannot be used with it.
    document.getElementById("organizations-count").disabled = by === "orgno";

    for (const input of form.querySelectorAll("input[name=column]")) {
        input.disabled = jsonBox.checked;
    }

    command.textContent = commandLine(activeFieldset(), parameters());
}

/**
 * Gives the fieldset for persons or organizations, whichever is chosen.
 *
 * @returns {HTMLFieldSetElement} The fieldset.
 */
function activeFieldset() {
    return document.getElementById(form.elements.mode.value);
}

/**
 * Turns the form into the query parameters of the endpoint. Empty fields are
 * left out, so the endpoint uses its default.
 *
 * @returns {URLSearchParams} The query parameters.
 */
function parameters() {
    const data = new FormData(form);
    const params = new URLSearchParams();
    for (const [name, value] of data) {
        if (!["mode", "by", "column"].includes(name) && value !== "") {
            params.append(name, value);
        }
    }

    if (jsonBox.checked) {
        params.set("format", "json");
    } else {
        params.set("format", "csv");
        const columns = data.getAll("column");
        if (columns.length > 0) {
            params.set("columns", columns.join(","));
        }
    }
    return params;
}

/**
 * Writes the testudo command that does the same as the query parameters.
 *
 * @param {HTMLFieldSetElement} fieldset The fieldset for the command.
 * @param {URLSearchParams} params The query parameters.
 * @returns {string} The command.
 */
function commandLine(fieldset, params) {
    const parts = ["testudo", fieldset.dataset.command];
    for (const name of new Set(params.keys())) {
        const value = params.getAll(name).join(",");
        parts.push(value === "true" ? `--${name}` : `--${name} ${quote(value)}`);
    }
    return parts.join(" ");
}

/**
 * Quotes a value for the shell when it needs it.
 *
 * @param {string} value The value.
 * @returns {string} The value, quoted if needed.
 */
function quote(value) {
    return /^[\w.,:/-]+$/.test(value) ? value : `'${value.replaceAll("'", "'\\''")}'`;
}

/**
 * Calls the endpoint with the form and shows the result.
 *
 * @param {SubmitEvent} event The submit event.
 */
async function find(event) {
    event.preventDefault();
    const fieldset = activeFieldset();
    const params = parameters();
    const isJSON = params.get("format") === "json";

    clearResult();
    setBusy(true);
    const started = performance.now();
    try {
        const response = await callApi(`${fieldset.dataset.endpoint}?${params}`);
        const body = await response.text();
        const seconds = ((performance.now() - started) / 1000).toFixed(1);
        if (!response.ok) {
            showError(errorMessage(body), response.status === 404 ? "warning" : "danger");
            statusText.textContent = `${response.status} after ${seconds} s`;
            return;
        }

        result = {
            body,
            type: isJSON ? "application/json" : "text/csv",
            filename: `${fieldset.id}-${params.get("env")}.${isJSON ? "json" : "csv"}`,
        };
        const count = isJSON ? showJSON(body) : showTable(parseCSV(body));
        statusText.textContent = `${count} ${fieldset.id} in ${seconds} s`;
        const asked = params.get("count");
        if (asked && count < Number(asked)) {
            statusText.textContent += ` (asked for ${asked}; rows with an empty column are left out)`;
        }
        copyButton.disabled = downloadButton.disabled = false;
    } catch (err) {
        showError(`The request failed: ${err.message}`, "danger");
        statusText.textContent = "Failed";
    } finally {
        setBusy(false);
    }
}

/**
 * Gives the message in an error response, {"error": "..."}.
 *
 * @param {string} body The response body.
 * @returns {string} The message.
 */
function errorMessage(body) {
    try {
        return JSON.parse(body).error || body;
    } catch {
        return body;
    }
}

/**
 * Parses CSV with quoted fields, as Go's encoding/csv writes it.
 *
 * @param {string} text The CSV.
 * @returns {string[][]} The rows, the header first.
 */
function parseCSV(text) {
    const rows = [];
    let row = [];
    let field = "";
    let quoted = false;
    for (let i = 0; i < text.length; i++) {
        const c = text[i];
        if (quoted) {
            if (c === "\"" && text[i + 1] === "\"") {
                field += "\"";
                i++;
            } else if (c === "\"") {
                quoted = false;
            } else {
                field += c;
            }
        } else if (c === "\"") {
            quoted = true;
        } else if (c === ",") {
            row.push(field);
            field = "";
        } else if (c === "\n") {
            row.push(field);
            rows.push(row);
            row = [];
            field = "";
        } else if (c !== "\r") {
            field += c;
        }
    }
    if (field !== "" || row.length > 0) {
        row.push(field);
        rows.push(row);
    }
    return rows;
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
 * Shows an error above the result.
 *
 * @param {string} message The message.
 * @param {string} level A Bootstrap alert level, warning or danger.
 */
function showError(message, level) {
    errorBox.className = `alert alert-${level} m-3`;
    errorBox.textContent = message;
    errorBox.hidden = false;
}

/**
 * Removes the last result and error.
 */
function clearResult() {
    result = null;
    copyButton.disabled = downloadButton.disabled = true;
    errorBox.hidden = table.hidden = raw.hidden = true;
    table.tHead.replaceChildren();
    table.tBodies[0].replaceChildren();
    raw.textContent = "";
}

/**
 * Shows that a request is running, and stops a second one.
 *
 * @param {boolean} busy Whether a request is running.
 */
function setBusy(busy) {
    findButton.disabled = busy;
    findButton.querySelector(".spinner-border").hidden = !busy;
    findButton.querySelector(".label").textContent = busy ? "Finding…" : "Find";
    if (busy) {
        statusText.textContent = "Searching Tenor and looking the hits up in Register…";
    }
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
