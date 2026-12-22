// The form: fills it with the choices from GET /options, shows the fields
// that apply to what is chosen, and turns it into the query parameters of
// the endpoint. Only what is shown is sent, since a disabled field is left
// out of the form data. What to find, persons, organizations or roles, is
// chosen in the navbar, and is in the address, e.g. #roles.

import { commandLine } from "./command.js";

const navLinks = [...document.querySelectorAll("a[data-mode]")];
const modes = navLinks.map((link) => link.dataset.mode);
const form = document.getElementById("find-form");
const findButton = document.getElementById("find");
const randomButton = document.getElementById("random-organization");
const jsonBox = document.getElementById("json");
const command = document.getElementById("command");
const unitTypeSelect = document.getElementById("unit-type");
const roleSelect = document.getElementById("role");
const rolleinnehaverSelect = document.getElementById("rolleinnehaver");
const vergeSelect = document.getElementById("verge");

// From GET /options: all the roles a person can have in an organization, and
// the ones persons have in organizations of each unit type, and in the
// organizations that hold each rolleinnehaver role.
let roles = [];
let roleByUnitType = {};
let roleByRolleinnehaver = {};

// What to find: persons, organizations or roles. It is also the id of the
// fieldset with the fields for it.
let mode = modes[0];

/**
 * Fills the form with the choices and wires up its events.
 *
 * @param {object} options The choices from GET /options.
 * @param {function(): void} onSubmit Called when the form is sent.
 */
export function setUpForm(options, onSubmit) {
    ({ roleByUnitType, roleByRolleinnehaver } = options.organizations);
    // Unit types are listed by name and roles alphabetically, in Norwegian
    // order (æ, ø and å last).
    roles = options.organizations.role.toSorted((a, b) => a.localeCompare(b, "nb"));
    fillSelect("env", options.environments, [options.defaultEnv]);
    const { unitTypeNames } = options.organizations;
    const unitTypes = options.organizations.unitTypes.toSorted((a, b) =>
        (unitTypeNames[a] ?? a).localeCompare(unitTypeNames[b] ?? b, "nb"));
    // None is chosen at first: that gives AS, or with a role every unit type
    // that has it.
    fillSelect("unit-type", unitTypes, [], unitTypeNames);
    fillSelect("role", roles, []);
    fillSelect("rolleinnehaver", options.organizations.rolleinnehaver, []);
    fillSelect("verge", options.persons.verge, []);
    fillColumns("persons", options.persons);
    fillColumns("organizations", options.organizations);

    form.addEventListener("input", update);
    form.addEventListener("change", update);
    form.addEventListener("submit", (event) => {
        event.preventDefault();
        onSubmit();
    });
    for (const link of navLinks) {
        link.addEventListener("click", (event) => {
            // Ctrl+click and the like open the link in a new tab, as usual.
            if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
                return;
            }
            // Followed, the link would scroll to the fieldset with the same
            // id. The organizations of a roles search are dropped from the
            // address, since they would bring Roles back on reload.
            event.preventDefault();
            history.pushState(null, "", `${location.pathname}#${link.dataset.mode}`);
            setMode(link.dataset.mode);
        });
    }
    // Back and Forward go to what was chosen before.
    window.addEventListener("popstate", () => setMode(modeInAddress()));
    setMode(modeInAddress());
}

/**
 * Gives what the form asks for.
 *
 * @returns {{mode: string, endpoint: string, params: URLSearchParams}} persons, organizations or roles, the path of the endpoint, and its query parameters.
 */
export function currentSearch() {
    const fieldset = activeFieldset();
    return { mode: fieldset.id, endpoint: fieldset.dataset.endpoint, params: parameters() };
}

/**
 * Gives the chosen environment.
 *
 * @returns {string} The environment, e.g. at23.
 */
export function currentEnv() {
    return form.elements.env.value;
}

/**
 * Switches to Roles and puts organization numbers in the form, as if they
 * were typed.
 *
 * @param {string} organizationNumbers Comma-separated organization numbers.
 * @param {string} [env] The environment, if it should change and is one of the choices.
 */
export function setRoleOrganizations(organizationNumbers, env) {
    document.getElementById("roles-organisasjonsnummer").value = organizationNumbers;
    if (env && [...form.elements.env.options].some((option) => option.value === env)) {
        form.elements.env.value = env;
    }
    setMode("roles");
}

/**
 * Shows the fields for persons, organizations or roles, and marks it in the
 * navbar.
 *
 * @param {string} newMode persons, organizations or roles.
 */
function setMode(newMode) {
    mode = newMode;
    for (const link of navLinks) {
        const active = link.dataset.mode === mode;
        link.classList.toggle("active", active);
        if (active) {
            link.setAttribute("aria-current", "page");
        } else {
            link.removeAttribute("aria-current");
        }
    }
    update();
}

/**
 * Gives what to find from the address, e.g. #roles, or persons when it says
 * nothing.
 *
 * @returns {string} persons, organizations or roles.
 */
function modeInAddress() {
    const fromHash = location.hash.slice(1);
    return modes.includes(fromHash) ? fromHash : modes[0];
}

/**
 * Shows on the Find button that a request is running, and stops a second
 * one.
 *
 * @param {boolean} busy Whether a request is running.
 */
export function setBusy(busy) {
    findButton.disabled = randomButton.disabled = busy;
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
 * checked, under a heading for each source the values come from, Tenor or
 * Register. The sources and the columns in each keep testudo's order.
 *
 * @param {string} mode persons or organizations.
 * @param {{columns: string[], defaultColumns: string[], columnSources: {[column: string]: string}}} options The columns from GET /options.
 */
function fillColumns(mode, options) {
    const container = document.querySelector(`[data-columns="${mode}"]`);
    const bySource = Map.groupBy(options.columns, (name) => options.columnSources?.[name]);
    for (const [source, names] of bySource) {
        // A testudo without columnSources gives the columns without headings.
        if (source) {
            const heading = document.createElement("div");
            Object.assign(heading, { className: "columns-source", textContent: `From ${source}` });
            container.append(heading);
        }
        for (const name of names) {
            container.append(columnCheckbox(mode, name, options.defaultColumns.includes(name)));
        }
    }
}

/**
 * Makes the checkbox of a column.
 *
 * @param {string} mode persons or organizations.
 * @param {string} name The column.
 * @param {boolean} checked Whether it is one of the default columns.
 * @returns {HTMLDivElement} The checkbox with its label.
 */
function columnCheckbox(mode, name, checked) {
    const id = `${mode}-column-${name}`;
    const div = document.createElement("div");
    div.className = "form-check";
    const input = document.createElement("input");
    Object.assign(input, { id, type: "checkbox", name: "column", value: name, className: "form-check-input", checked });
    const label = document.createElement("label");
    Object.assign(label, { htmlFor: id, className: "form-check-label" });
    // A column is a path without spaces, so a line may only break before
    // each dot: a long one wraps at its parts instead of running into the
    // next column.
    label.append(...name.split(".").flatMap((part, i) => (i === 0 ? [part] : [document.createElement("wbr"), `.${part}`])));
    div.append(input, label);
    return div;
}

/**
 * Shows the fields for what is chosen, and the command that does the same.
 */
function update() {
    for (const fieldset of form.querySelectorAll("fieldset[data-endpoint]")) {
        fieldset.disabled = fieldset.hidden = fieldset.id !== mode;
    }

    const by = form.elements.by.value;
    for (const fieldset of form.querySelectorAll("fieldset[data-by]")) {
        fieldset.disabled = fieldset.hidden = fieldset.dataset.by !== by;
    }
    // --organisasjonsnummer fetches one of each, and --count cannot be used
    // with it.
    document.getElementById("organizations-count").disabled = by === "organisasjonsnummer";
    listRoles(by);
    // --exact-roles needs --role.
    form.elements["exact-roles"].disabled = roleSelect.selectedOptions.length === 0;
    // --verge, --without-roles and --kql cannot be used together.
    const verge = vergeSelect.selectedOptions.length > 0;
    const withoutRoles = form.elements["without-roles"];
    form.elements.kql.disabled = verge || withoutRoles.checked;
    withoutRoles.disabled = verge || (!withoutRoles.checked && form.elements.kql.value !== "");

    for (const input of form.querySelectorAll("input[name=column]")) {
        input.disabled = jsonBox.checked;
    }
    // Roles are always JSON, shown as cards.
    document.getElementById("json-option").hidden = mode === "roles";

    command.textContent = commandLine(activeFieldset().dataset.command, parameters());
}

/**
 * Lists only the roles persons have in organizations of the chosen unit
 * types, or in the organizations that hold the chosen rolleinnehaver role, so
 * the form does not offer a role that will never be found. With no unit type
 * chosen, a role searches every unit type that has it, so the roles of all
 * unit types are listed. With organization numbers the organizations are not
 * known, so all roles are listed. A chosen role that is no longer listed is
 * dropped, since it would still be sent.
 *
 * @param {string} by How organizations are found: unit-type, organisasjonsnummer or rolleinnehaver.
 */
function listRoles(by) {
    let listable = roles;
    if (by === "unit-type") {
        const chosen = [...unitTypeSelect.selectedOptions].map((option) => option.value);
        const unitTypes = chosen.length > 0 ? chosen : Object.keys(roleByUnitType);
        const found = new Set(unitTypes.flatMap((unitType) => roleByUnitType[unitType] ?? roles));
        listable = roles.filter((role) => found.has(role));
    } else if (by === "rolleinnehaver") {
        const found = new Set(roleByRolleinnehaver[rolleinnehaverSelect.value] ?? roles);
        listable = roles.filter((role) => found.has(role));
    }

    const listed = [...roleSelect.options].map((option) => option.value);
    if (listed.join() === listable.join()) {
        return;
    }
    const selected = [...roleSelect.selectedOptions].map((option) => option.value);
    roleSelect.replaceChildren();
    fillSelect("role", listable, selected);
}

/**
 * Gives the fieldset for persons, organizations or roles, whichever is
 * chosen.
 *
 * @returns {HTMLFieldSetElement} The fieldset.
 */
function activeFieldset() {
    return document.getElementById(mode);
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
        if (!["by", "column"].includes(name) && value !== "") {
            params.append(name, value);
        }
    }

    // The roles are shown as cards, made from the JSON.
    if (jsonBox.checked || mode === "roles") {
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
