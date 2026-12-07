// The form: fills it with the choices from GET /options, shows the fields
// that apply to what is chosen, and turns it into the query parameters of
// the endpoint. Only what is shown is sent, since a disabled field is left
// out of the form data.

import { commandLine } from "./command.js";

const form = document.getElementById("find-form");
const findButton = document.getElementById("find");
const jsonBox = document.getElementById("json");
const command = document.getElementById("command");
const unitTypeSelect = document.getElementById("unit-type");
const personRoleSelect = document.getElementById("person-role");

// From GET /options: all the person roles, the ones organizations of each
// unit type have, and the unit type searched for when none is chosen.
let personRoles = [];
let personRolesByUnitType = {};
let defaultUnitType = "";

/**
 * Fills the form with the choices and wires up its events.
 *
 * @param {object} options The choices from GET /options.
 * @param {function(): void} onSubmit Called when the form is sent.
 */
export function setUpForm(options, onSubmit) {
    ({ personRolesByUnitType, defaultUnitType } = options.organizations);
    // Unit types are listed by name and person roles alphabetically, in
    // Norwegian order (æ, ø and å last).
    personRoles = options.organizations.personRoles.toSorted((a, b) => a.localeCompare(b, "nb"));
    fillSelect("env", options.environments, [options.defaultEnv]);
    const { unitTypeNames } = options.organizations;
    const unitTypes = options.organizations.unitTypes.toSorted((a, b) =>
        (unitTypeNames[a] ?? a).localeCompare(unitTypeNames[b] ?? b, "nb"));
    fillSelect("unit-type", unitTypes, [defaultUnitType], unitTypeNames);
    fillSelect("person-role", personRoles, []);
    fillSelect("role", options.organizations.roles, []);
    fillColumns("persons", options.persons);
    fillColumns("organizations", options.organizations);

    form.addEventListener("input", update);
    form.addEventListener("change", update);
    form.addEventListener("submit", (event) => {
        event.preventDefault();
        onSubmit();
    });
    update();
}

/**
 * Gives what the form asks for.
 *
 * @returns {{mode: string, endpoint: string, params: URLSearchParams}} persons or organizations, the path of the endpoint, and its query parameters.
 */
export function currentSearch() {
    const fieldset = activeFieldset();
    return { mode: fieldset.id, endpoint: fieldset.dataset.endpoint, params: parameters() };
}

/**
 * Shows on the Find button that a request is running, and stops a second
 * one.
 *
 * @param {boolean} busy Whether a request is running.
 */
export function setBusy(busy) {
    findButton.disabled = busy;
    findButton.querySelector(".spinner-border").hidden = !busy;
    findButton.querySelector(".label").textContent = busy ? "Finding…" : "Find";
}

/**
 * Adds an option to the select for each value. A value with a name is shown
 * as "name (value)", with the whole text on hover, since a long name is cut
 * off in the list.
 *
 * @param {string} id The id of the select.
 * @param {string[]} values The values.
 * @param {string[]} selected The values that start selected.
 * @param {{[value: string]: string}} [names] The name of each value.
 */
function fillSelect(id, values, selected, names = {}) {
    const select = document.getElementById(id);
    for (const value of values) {
        const text = names[value] ? `${names[value]} (${value})` : value;
        const option = new Option(text, value, false, selected.includes(value));
        option.title = text;
        select.add(option);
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
    listPersonRoles(by);

    for (const input of form.querySelectorAll("input[name=column]")) {
        input.disabled = jsonBox.checked;
    }

    command.textContent = commandLine(activeFieldset().dataset.command, parameters());
}

/**
 * Lists only the person roles that organizations of the chosen unit types
 * have, so the form does not offer a role that will never be found. With
 * organization numbers or a tilrettelegger role the unit types are not
 * known, so all roles are listed. A chosen role that is no longer listed is
 * dropped, since it would still be sent.
 *
 * @param {string} by How organizations are found: unit-type, orgno or role.
 */
function listPersonRoles(by) {
    let roles = personRoles;
    if (by === "unit-type") {
        const chosen = [...unitTypeSelect.selectedOptions].map((option) => option.value);
        const unitTypes = chosen.length > 0 ? chosen : [defaultUnitType];
        const found = new Set(unitTypes.flatMap((unitType) => personRolesByUnitType[unitType] ?? personRoles));
        roles = personRoles.filter((role) => found.has(role));
    }

    const listed = [...personRoleSelect.options].map((option) => option.value);
    if (listed.join() === roles.join()) {
        return;
    }
    const selected = [...personRoleSelect.selectedOptions].map((option) => option.value);
    personRoleSelect.replaceChildren();
    fillSelect("person-role", roles, selected);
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
