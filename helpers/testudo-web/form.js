// The form: fills it with the choices from GET /options, shows the fields
// that apply to what is chosen, and turns it into the query parameters of
// the endpoint. Only what is shown is sent, since a disabled field is left
// out of the form data. What to find, persons or organizations, is chosen in
// the navbar, and is in the address, e.g. #organizations.

import { columnLabel, defaultColumnsFor, isVergeColumn } from "./columns.js";
import { commandLine } from "./command.js";
import { vergePackageNames } from "./verge-packages.js";

const navLinks = [...document.querySelectorAll("a[data-mode]")];
const modes = navLinks.map((link) => link.dataset.mode);
const form = document.getElementById("find-form");
const findButton = document.getElementById("find");
const jsonBox = document.getElementById("json");
const command = document.getElementById("command");
const unitTypeSelect = document.getElementById("unit-type");
const personRoleSelect = document.getElementById("person-role");
const organizationRoleSelect = document.getElementById("organization-role");
const vergeSelect = document.getElementById("verge");

// The verge role chosen when Er verge or Har verge is picked and no role is:
// testudo finds verges by their roles, and this one many verges have.
const defaultVergeRole = "skatteetaten-skatt";

// Columns that only have values for some searches. testudo leaves out rows
// with an empty column, so each can only be checked when its search is
// chosen, and the ones in auto are checked then, and unchecked otherwise.
// They are for verges (the ward, so the table shows both persons in each
// pair, and links to the vergemål), dead persons, organizations that hold a
// role in another enhet (where it is registered), and underenheter (their
// hovedenhet).
const conditionalColumns = [
    {
        mode: "persons",
        has: (/** @type {string} */ name) => isVergeColumn(name),
        when: () => Boolean(vergeRelationChosen()),
        auto: ["wardPersonIdentifier", "wardDisplayName", "wardPartyUuid"],
    },
    {
        mode: "persons",
        has: (/** @type {string} */ name) => name === "dateOfDeath",
        when: () => personKindChosen() === "dead",
        auto: ["dateOfDeath"],
    },
    {
        mode: "organizations",
        has: (/** @type {string} */ name) => name === "organizationRole" || name.startsWith("roleIn"),
        when: () => form.elements.by.value === "organization-role",
        auto: ["organizationRole", "roleInOrganizationIdentifier", "roleInDisplayName"],
    },
    {
        mode: "organizations",
        has: (/** @type {string} */ name) => name.startsWith("hovedenhet"),
        when: () => form.elements.by.value === "unit-type" && form.elements.subunits.checked,
        auto: ["hovedenhetOrganizationIdentifier", "hovedenhetDisplayName"],
    },
];

// From GET /options: all the person roles, and the ones organizations of each
// unit type, and the holders of each organization role, have.
let personRoles = [];
let personRolesByUnitType = {};
let personRolesByOrganizationRole = {};

// What to find: persons or organizations, the id of the fieldset with the
// fields for it, or special for the Spesial-caser tab, which has no form.
let mode = modes[0];

/**
 * Fills the form with the choices and wires up its events.
 *
 * @param {import("./api.js").Options} options The choices from GET /options.
 * @param {function(): void} onSubmit Called when the form is sent.
 */
export function setUpForm(options, onSubmit) {
    ({ personRolesByUnitType, personRolesByOrganizationRole } = options.organizations);
    // Unit types are listed by name and person roles alphabetically, in
    // Norwegian order (æ, ø and å last).
    personRoles = options.organizations.personRoles.toSorted((a, b) => a.localeCompare(b, "nb"));
    fillSelect("env", options.environments, [options.defaultEnv]);
    const { unitTypeNames } = options.organizations;
    const unitTypes = options.organizations.unitTypes.toSorted((a, b) =>
        (unitTypeNames[a] ?? a).localeCompare(unitTypeNames[b] ?? b, "nb"));
    // None is chosen at first: that gives AS, or with a person role every
    // unit type that has it.
    fillSelect("unit-type", unitTypes, [], unitTypeNames);
    fillSelect("person-role", personRoles, []);
    fillSelect("organization-role", options.organizations.organizationRoles, []);
    // Shown by the names of their access packages, e.g. Skatteetaten - Skatt,
    // with testudo's name on hover, since the names are long.
    fillSelect("verge", options.persons.vergeRoles, [], vergePackageNames, false);
    fillColumns("persons", options.persons);
    fillColumns("organizations", options.organizations);
    choosePersonKind();

    // Before the form's own change event, which updates the command.
    form.elements["person-kind"].addEventListener("change", choosePersonKind);
    for (const input of [...form.elements.by, form.elements.subunits]) {
        input.addEventListener("change", checkConditionalColumns);
    }
    form.addEventListener("input", update);
    // The environment is in the top bar, outside the form, so its events do
    // not reach the form.
    form.elements.env.addEventListener("change", update);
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
            // id. The organization numbers of a search are dropped from the
            // address, since they would bring that search back on reload.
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
 * @returns {{mode: string, endpoint: string, params: URLSearchParams, vergeRelation: string, summary: string[]}} persons or organizations, the path of the endpoint, its query parameters, for persons whether they are verges (is) or have one (has), and what is searched for in words.
 */
export function currentSearch() {
    const fieldset = activeFieldset();
    const vergeRelation = mode === "persons" ? vergeRelationChosen() : "";
    return { mode: fieldset.id, endpoint: fieldset.dataset.endpoint, params: parameters(), vergeRelation, summary: describeSearch() };
}

/**
 * Tells whether a search form is shown, so there is a search to make; it is
 * not on Spesial-caser.
 *
 * @returns {boolean} Whether Personer or Virksomheter is chosen.
 */
export function isSearchMode() {
    return Boolean(activeFieldset());
}

/**
 * Says what the form searches for, in the words of the form, for the
 * summary over the result: the environment, then only what is chosen, e.g.
 * "ER-rolle: styreleder". The count is left out, since the result says
 * how many were found.
 *
 * @returns {string[]} The parts.
 */
function describeSearch() {
    const parts = [currentEnv()];
    const chosen = (/** @type {HTMLSelectElement} */ select) => [...select.selectedOptions].map((option) => option.value).join(", ");
    if (mode === "persons") {
        const kind = form.elements["person-kind"];
        parts.push(kind.selectedOptions[0].text);
        if (vergeRelationChosen()) {
            parts.push(`Vergefullmakt: ${[...vergeSelect.selectedOptions].map((option) => option.text).join(", ")}`);
        } else if (!form.elements.kql.disabled && form.elements.kql.value) {
            parts.push(`KQL: ${form.elements.kql.value}`);
        }
        return parts;
    }
    const by = form.elements.by.value;
    if (by === "orgno") {
        parts.push(`Org.nummer: ${form.elements.orgno.value}`);
    } else if (by === "organization-role") {
        parts.push(`Rolle i en annen enhet: ${form.elements["organization-role"].value}`);
    } else {
        const unitTypes = chosen(unitTypeSelect);
        parts.push(unitTypes ? `Organisasjonsform: ${unitTypes}` : personRoleSelect.selectedOptions.length > 0 ? "Alle organisasjonsformer med rollen" : "Organisasjonsform: AS");
        if (form.elements.subunits.checked) {
            parts.push("Underenheter");
        }
        if (form.elements["min-subunits"].value) {
            parts.push(`Minst ${form.elements["min-subunits"].value} underenheter`);
        }
    }
    if (personRoleSelect.selectedOptions.length > 0) {
        parts.push(`ER-rolle: ${chosen(personRoleSelect)}`);
        if (form.elements["exact-person-roles"].checked) {
            parts.push("Akkurat disse rollene");
        }
    }
    return parts;
}

/**
 * Gives which persons are asked for, from Hvilke personer?.
 *
 * @returns {string} is for verges, has for persons with one, dead, or empty for any person.
 */
function personKindChosen() {
    return form.elements["person-kind"].value;
}

/**
 * Gives whether persons who are verges (is) or have one (has) are asked for.
 *
 * @returns {string} is, has, or empty.
 */
function vergeRelationChosen() {
    const kind = personKindChosen();
    return kind === "is" || kind === "has" ? kind : "";
}

/**
 * Sets up the form for the persons chosen in Hvilke personer?. Verges and
 * persons with one are the same pairs of a verge and a ward with --verge, so
 * a role is chosen if none is.
 */
function choosePersonKind() {
    if (vergeRelationChosen() && vergeSelect.selectedOptions.length === 0) {
        for (const option of vergeSelect.options) {
            option.selected = option.value === defaultVergeRole;
        }
    }
    checkConditionalColumns();
}

/**
 * Checks the columns for the search that is chosen, and unchecks those for
 * the others, as conditionalColumns says.
 */
function checkConditionalColumns() {
    for (const rule of conditionalColumns) {
        const chosen = rule.when();
        for (const input of form.querySelectorAll(`[data-columns=${rule.mode}] input[name=column]`)) {
            if (rule.has(input.value)) {
                input.checked = chosen && rule.auto.includes(input.value);
            }
        }
    }
}

/**
 * Tells whether a column has values in the search that is chosen.
 *
 * @param {string} columnMode persons or organizations.
 * @param {string} name testudo's name for the column.
 * @returns {boolean} False for a column whose search is not chosen.
 */
function columnAvailable(columnMode, name) {
    return conditionalColumns.every((rule) => rule.mode !== columnMode || !rule.has(name) || rule.when());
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
 * Switches to finding organizations by organization number, and puts the
 * numbers in the form, as if they were typed.
 *
 * @param {string} organizationNumbers Comma-separated organization numbers.
 * @param {string} [env] The environment, if it should change and is one of the choices.
 */
export function setOrganizationNumbers(organizationNumbers, env) {
    form.elements.by.value = "orgno";
    form.elements.orgno.value = organizationNumbers;
    if (env && [...form.elements.env.options].some((option) => option.value === env)) {
        form.elements.env.value = env;
    }
    setMode("organizations");
}

/**
 * Shows the fields for persons or organizations, and marks it in the navbar.
 *
 * @param {string} newMode persons or organizations.
 */
function setMode(newMode) {
    mode = newMode;
    for (const link of navLinks) {
        const active = link.dataset.mode === mode;
        if (active) {
            link.setAttribute("aria-current", "page");
        } else {
            link.removeAttribute("aria-current");
        }
    }
    // Spesial-caser is a page of its own instead of the form and the result.
    document.getElementById("search-page").hidden = mode === "special";
    document.getElementById("special-page").hidden = mode !== "special";
    update();
}

/**
 * Gives what to find from the address, e.g. #organizations, or persons when
 * it says nothing. #roles, from before the roles were shown under
 * organizations, gives organizations.
 *
 * @returns {string} persons or organizations.
 */
function modeInAddress() {
    const fromHash = location.hash.slice(1) === "roles" ? "organizations" : location.hash.slice(1);
    return modes.includes(fromHash) ? fromHash : modes[0];
}

/**
 * Shows on the Find button that a request is running, and stops a second
 * one.
 *
 * @param {boolean} busy Whether a request is running.
 */
export function setBusy(busy) {
    findButton.disabled = busy;
    findButton.querySelector(".ds-spinner").hidden = !busy;
    findButton.querySelector(".label").textContent = busy ? "Finner…" : "Finn";
}

/**
 * Adds an option to the select for each value. A value with a name is shown
 * as "name (value)", or as the name alone, with the whole text on hover,
 * since a long name is cut off in the list.
 *
 * @param {string} id The id of the select.
 * @param {string[]} values The values.
 * @param {string[]} selected The values that start selected.
 * @param {{[value: string]: string}} [names] The name of each value.
 * @param {boolean} [withValue] Whether to show the value after the name.
 */
function fillSelect(id, values, selected, names = {}, withValue = true) {
    const select = document.getElementById(id);
    for (const value of values) {
        const full = names[value] ? `${names[value]} (${value})` : value;
        const text = names[value] && !withValue ? names[value] : full;
        const option = new Option(text, value, false, selected.includes(value));
        option.title = full;
        select.add(option);
    }
}

/**
 * Adds a checkbox for each column of a command, with its default columns
 * checked. A column the page has its own name for shows both.
 *
 * @param {string} mode persons or organizations.
 * @param {{columns: string[], defaultColumns: string[]}} options The columns from GET /options.
 */
function fillColumns(mode, options) {
    const container = document.querySelector(`[data-columns="${mode}"]`);
    const checked = defaultColumnsFor(mode, options.defaultColumns);
    for (const name of options.columns) {
        const id = `${mode}-column-${name}`;
        const field = document.createElement("ds-field");
        field.className = "ds-field";
        const input = document.createElement("input");
        Object.assign(input, { id, type: "checkbox", name: "column", value: name, className: "ds-input" });
        input.checked = checked.includes(name);
        const label = document.createElement("label");
        const text = columnLabel(name) === name ? name : `${columnLabel(name)} (${name})`;
        Object.assign(label, { htmlFor: id, className: "ds-label", textContent: text });
        label.dataset.weight = "regular";
        field.append(input, label);
        container.append(field);
    }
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
    // --orgno fetches one of each, and --count cannot be used with it.
    document.getElementById("organizations-count").disabled = by === "orgno";
    listPersonRoles(by);
    // --exact-person-roles needs --person-role.
    form.elements["exact-person-roles"].disabled = personRoleSelect.selectedOptions.length === 0;
    // The verge roles are for verges and persons with one. --verge and --dead
    // cannot be used with --kql.
    const kind = personKindChosen();
    const vergeRelation = vergeRelationChosen();
    const vergeFieldset = form.querySelector("fieldset[data-verge]");
    vergeFieldset.disabled = vergeFieldset.hidden = !vergeRelation;
    form.elements.dead.disabled = kind !== "dead";
    form.elements.kql.disabled = Boolean(kind);

    // The columns are under Teknisk, outside the fieldsets, so only those
    // for what is chosen are shown and sent.
    for (const container of form.querySelectorAll("[data-columns]")) {
        container.hidden = container.dataset.columns !== mode;
        for (const input of container.querySelectorAll("input[name=column]")) {
            const empty = !columnAvailable(container.dataset.columns, input.value);
            input.disabled = container.hidden || jsonBox.checked || empty;
        }
    }

    // Spesial-caser has no form, so no command.
    if (activeFieldset()) {
        command.textContent = commandLine(activeFieldset().dataset.command, parameters());
    }
}

/**
 * Lists only the person roles that organizations of the chosen unit types,
 * or the holders of the chosen organization role, have, so the form does not
 * offer a role that will never be found. With no unit type chosen, a person
 * role searches every unit type that has it, so the roles of all unit types
 * are listed. With organization numbers the organizations are not known, so
 * all roles are listed. A chosen role that is no longer listed is dropped,
 * since it would still be sent.
 *
 * @param {string} by How organizations are found: unit-type, orgno or organization-role.
 */
function listPersonRoles(by) {
    let roles = personRoles;
    if (by === "unit-type") {
        const chosen = [...unitTypeSelect.selectedOptions].map((option) => option.value);
        const unitTypes = chosen.length > 0 ? chosen : Object.keys(personRolesByUnitType);
        const found = new Set(unitTypes.flatMap((unitType) => personRolesByUnitType[unitType] ?? personRoles));
        roles = personRoles.filter((role) => found.has(role));
    } else if (by === "organization-role") {
        const found = new Set(personRolesByOrganizationRole[organizationRoleSelect.value] ?? personRoles);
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
        if (!["by", "person-kind", "column"].includes(name) && value !== "") {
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
