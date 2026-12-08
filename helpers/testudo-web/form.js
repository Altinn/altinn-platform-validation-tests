// The form: fills it with the choices from GET /options, shows the fields
// that apply to what is chosen, and turns it into the query parameters of
// the endpoint. Only what is shown is sent, since a disabled field is left
// out of the form data. What to find, persons, organizations or roles, is
// chosen in the navbar, and is in the address, e.g. #roles. The form is kept
// in the browser, so it is as it was the next time the page opens, and in the
// address of the page, so a link to it opens the same search.

import { copyText } from "./clipboard.js";
import { commandLine } from "./command.js";

const navLinks = [...document.querySelectorAll("a[data-mode]")].map((link) => /** @type {HTMLAnchorElement} */ (link));
const modes = navLinks.map((link) => link.dataset.mode);
const form = /** @type {HTMLFormElement} */ (document.getElementById("find-form"));
const findButton = /** @type {HTMLButtonElement} */ (document.getElementById("find"));
const randomButton = /** @type {HTMLButtonElement} */ (document.getElementById("random-organization"));
const jsonBox = /** @type {HTMLInputElement} */ (document.getElementById("json"));
const command = document.getElementById("command");
const moreOptions = /** @type {HTMLDetailsElement} */ (document.getElementById("more"));
const moreSummary = document.getElementById("more-summary");

const storageKey = "testudo-web-form";

// From GET /options: all the person roles, the ones organizations of each
// unit type have, and the unit type searched for when none is chosen.
let personRoles = [];
let personRolesByUnitType = {};
let defaultUnitType = "";
let defaultEnv = "";

// What to find: persons, organizations or roles. It is also the id of the
// fieldset with the fields for it.
let mode = modes[0];

/**
 * Fills the form with the choices, puts back what was chosen last time or
 * what the link asks for, and wires up its events.
 *
 * @param {object} options The choices from GET /options.
 * @param {function(): void} onSubmit Called when the form is sent.
 * @returns {boolean} Whether the page was opened from a link to a search.
 */
export function setUpForm(options, onSubmit) {
    // Read before the form is put back, which rewrites the address.
    const link = new URLSearchParams(location.search);
    const linkedMode = location.hash.slice(1);
    ({ personRolesByUnitType, defaultUnitType } = options.organizations);
    // Unit types are listed by name and person roles alphabetically, in
    // Norwegian order (æ, ø and å last).
    personRoles = options.organizations.personRoles.toSorted((a, b) => a.localeCompare(b, "nb"));
    defaultEnv = options.defaultEnv;
    fillEnvironments(options.environments, defaultEnv);
    const { unitTypeNames } = options.organizations;
    const unitTypes = options.organizations.unitTypes.toSorted((a, b) =>
        (unitTypeNames[a] ?? a).localeCompare(unitTypeNames[b] ?? b, "nb"));
    fillChecklist("unit-type", unitTypes, [defaultUnitType], unitTypeNames);
    fillChecklist("person-role", personRoles, []);
    fillSelect("role", options.organizations.roles);
    fillColumns("persons", options.persons);
    fillColumns("organizations", options.organizations);
    for (const picklist of form.querySelectorAll(".picklist")) {
        setUpPicklist(/** @type {HTMLElement} */ (picklist));
    }

    restore();
    if (modes.includes(linkedMode)) {
        mode = linkedMode;
    } else if (modes.includes(link.get("mode"))) {
        mode = link.get("mode");
    } else if (link.has("orgno") && !link.has("by")) {
        // A link to roles, e.g. ?orgno=310343013&env=tt02.
        mode = "roles";
    }
    const fromLink = [...link.keys()].length > 0;
    if (fromLink) {
        applyLink(link);
    }
    setMode(mode);
    form.addEventListener("input", update);
    form.addEventListener("change", update);
    moreOptions.addEventListener("toggle", save);
    form.addEventListener("submit", (event) => {
        event.preventDefault();
        onSubmit();
    });
    form.addEventListener("keydown", (event) => {
        if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
            form.requestSubmit();
        }
    });
    document.getElementById("copy-command").addEventListener("click", () => copyText(command.textContent, "the command"));
    for (const link of navLinks) {
        link.addEventListener("click", (event) => {
            // Ctrl+click and the like open the link in a new tab, as usual.
            if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
                return;
            }
            // Followed, the link would scroll to the fieldset with the same id.
            event.preventDefault();
            history.pushState(null, "", `${location.pathname}#${link.dataset.mode}`);
            setMode(link.dataset.mode);
        });
    }
    // Back and Forward go to what was chosen before.
    window.addEventListener("popstate", () => setMode(modeInAddress()));
    document.getElementById("copy-link").addEventListener("click", () => copyText(location.href, "the link to the search"));
    document.getElementById("reset").addEventListener("click", () => {
        localStorage.removeItem(storageKey);
        location.href = location.pathname;
    });
    return fromLink;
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
    return /** @type {RadioNodeList} */ (form.elements.namedItem("env")).value;
}

/**
 * Switches to Roles and puts organization numbers in the form, as if they
 * were typed.
 *
 * @param {string} organizationNumbers Comma-separated organization numbers.
 */
export function setRoleOrganizations(organizationNumbers) {
    /** @type {HTMLInputElement} */ (document.getElementById("roles-orgno")).value = organizationNumbers;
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
 * Fills the form with one of the suggested searches. The other choices,
 * such as the environment and the columns, stay as they are.
 *
 * @param {{mode: string, count: string, unitType?: string}} preset What to find.
 */
export function applyPreset(preset) {
    /** @type {HTMLInputElement} */ (document.getElementById(`${preset.mode}-count`)).value = preset.count;
    if (preset.mode === "persons") {
        /** @type {HTMLInputElement} */ (document.getElementById("kql")).value = "";
    } else {
        check("by", "unit-type");
        for (const box of checkboxes("unit-type")) {
            box.checked = box.value === preset.unitType;
        }
        for (const box of checkboxes("person-role")) {
            box.checked = false;
        }
    }
    setMode(preset.mode);
}

/**
 * Shows on the Find button that a request is running, and stops a second
 * one.
 *
 * @param {boolean} busy Whether a request is running.
 */
export function setBusy(busy) {
    findButton.disabled = randomButton.disabled = busy;
    findButton.ariaBusy = String(busy);
    findButton.querySelector(".label").textContent = busy ? "Finding…" : "Find";
}

/**
 * Adds a radio button for each environment, in a segmented switch.
 *
 * @param {string[]} environments The environments.
 * @param {string} defaultEnv The environment that starts chosen.
 */
function fillEnvironments(environments, defaultEnv) {
    const container = document.getElementById("env");
    for (const env of environments) {
        const label = document.createElement("label");
        const input = document.createElement("input");
        Object.assign(input, { type: "radio", name: "env", value: env, id: `env-${env}`, checked: env === defaultEnv });
        label.append(input, env);
        container.append(label);
    }
}

/**
 * Adds an option to the select for each value.
 *
 * @param {string} id The id of the select.
 * @param {string[]} values The values.
 */
function fillSelect(id, values) {
    const select = /** @type {HTMLSelectElement} */ (document.getElementById(id));
    for (const value of values) {
        select.add(new Option(value, value));
    }
}

/**
 * Adds a checkbox for each value to the list in a picklist. A value with a
 * name is shown as "name (value)".
 *
 * @param {string} name The name of the checkboxes, which is the query parameter.
 * @param {string[]} values The values.
 * @param {string[]} selected The values that start checked.
 * @param {{[value: string]: string}} [names] The name of each value.
 */
function fillChecklist(name, values, selected, names = {}) {
    const list = form.querySelector(`[data-picklist="${name}"] .options`);
    for (const value of values) {
        const text = names[value] ? `${names[value]} (${value})` : value;
        list.append(checkbox(`${name}-${value}`, name, value, text, selected.includes(value)));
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
        container.append(checkbox(`${mode}-column-${name}`, "column", name, name, options.defaultColumns.includes(name)));
    }
}

/**
 * Makes a checkbox with its label, as a Designsystemet field.
 *
 * @param {string} id The id of the checkbox.
 * @param {string} name Its name.
 * @param {string} value Its value.
 * @param {string} text Its label.
 * @param {boolean} checked Whether it starts checked.
 * @returns {HTMLDivElement} The field.
 */
function checkbox(id, name, value, text, checked) {
    const div = document.createElement("div");
    div.className = "ds-field";
    const input = document.createElement("input");
    Object.assign(input, { id, type: "checkbox", name, value, checked, className: "ds-input" });
    const label = document.createElement("label");
    Object.assign(label, { htmlFor: id, className: "ds-label", textContent: text, title: text });
    div.append(input, label);
    return div;
}

/**
 * Wires up a picklist: the search field hides the choices that do not match,
 * and a chip for each checked choice unchecks it.
 *
 * @param {HTMLElement} picklist The picklist.
 */
function setUpPicklist(picklist) {
    const search = /** @type {HTMLInputElement} */ (picklist.querySelector("input[type=search]"));
    search.addEventListener("input", () => filterPicklist(picklist));
    picklist.querySelector(".chips").addEventListener("click", (event) => {
        const chip = /** @type {HTMLElement} */ (event.target).closest("button");
        if (chip) {
            const box = /** @type {HTMLInputElement} */ (document.getElementById(chip.dataset.for));
            box.checked = false;
            box.dispatchEvent(new Event("change", { bubbles: true }));
        }
    });
}

/**
 * Hides the choices in a picklist that do not match its search field.
 *
 * @param {HTMLElement} picklist The picklist.
 */
function filterPicklist(picklist) {
    const query = /** @type {HTMLInputElement} */ (picklist.querySelector("input[type=search]")).value.trim().toLowerCase();
    for (const field of picklist.querySelectorAll(".options .ds-field")) {
        /** @type {HTMLElement} */ (field).hidden = !field.textContent.toLowerCase().includes(query);
    }
}

/**
 * Shows a chip for each checked choice in a picklist.
 *
 * @param {HTMLElement} picklist The picklist.
 */
function showChips(picklist) {
    const chips = picklist.querySelector(".chips");
    chips.replaceChildren();
    for (const box of picklist.querySelectorAll(".options input:checked")) {
        const chip = document.createElement("button");
        Object.assign(chip, { type: "button", className: "chip", textContent: /** @type {HTMLInputElement} */ (box).value });
        chip.dataset.for = box.id;
        chip.ariaLabel = `Remove ${chip.textContent}`;
        chips.append(chip);
    }
}

/**
 * Shows the fields for what is chosen, and the command that does the same,
 * and keeps the form for the next visit.
 */
function update() {
    for (const fieldset of form.querySelectorAll("fieldset[data-endpoint], fieldset[data-mode]")) {
        const fs = /** @type {HTMLFieldSetElement} */ (fieldset);
        fs.disabled = fs.hidden = (fs.dataset.mode ?? fs.id) !== mode;
    }

    const by = /** @type {RadioNodeList} */ (form.elements.namedItem("by")).value;
    for (const fieldset of form.querySelectorAll("fieldset[data-by]")) {
        const fs = /** @type {HTMLFieldSetElement} */ (fieldset);
        fs.disabled = fs.hidden = fs.dataset.by !== by;
    }
    // --orgno fetches one of each, and --count cannot be used with it.
    /** @type {HTMLInputElement} */ (document.getElementById("organizations-count")).disabled = by === "orgno";
    listPersonRoles(by);

    for (const input of form.querySelectorAll("input[name=column]")) {
        /** @type {HTMLInputElement} */ (input).disabled = jsonBox.checked;
    }
    for (const picklist of form.querySelectorAll(".picklist")) {
        showChips(/** @type {HTMLElement} */ (picklist));
    }
    // Roles are always JSON, shown as cards, so they have no more options.
    moreOptions.parentElement.hidden = mode === "roles";

    moreSummary.textContent = describeMoreOptions();
    command.textContent = commandLine(activeFieldset().dataset.command, parameters());
    // Commas are allowed in a query, and the link is easier to read with them.
    history.replaceState(null, "", `?${String(linkParameters(by)).replaceAll("%2C", ",")}#${mode}`);
    save();
}

/**
 * Gives the query in the address of the page: how organizations are found,
 * and the query parameters, without format when it is the default or always
 * JSON. What to find is the fragment, e.g. #roles.
 *
 * @param {string} by How organizations are found.
 * @returns {URLSearchParams} The parameters.
 */
function linkParameters(by) {
    const link = new URLSearchParams();
    if (mode === "organizations") {
        link.set("by", by);
    }
    for (const [name, value] of parameters()) {
        if (!(name === "format" && (value === "csv" || mode === "roles"))) {
            link.append(name, value);
        }
    }
    return link;
}

/**
 * Fills the fields for what to find with what a link asks for. The fields
 * for the other modes are left as they were, and so is a value the form
 * does not offer.
 *
 * @param {URLSearchParams} link The parameters of the link.
 */
function applyLink(link) {
    if (form.querySelector(`input[name=env][value="${link.get("env")}"]`)) {
        check("env", link.get("env"));
    }
    if (mode === "roles") {
        setValue("roles-orgno", link.get("orgno") ?? "");
        update();
        return;
    }
    setValue(`${mode}-count`, link.get("count"));
    jsonBox.checked = link.get("format") === "json";
    if (mode === "persons") {
        setValue("kql", link.get("kql") ?? "");
    } else {
        if (form.querySelector(`input[name=by][value="${link.get("by")}"]`)) {
            check("by", link.get("by"));
        }
        for (const id of ["orgno", "min-subunits", "role"]) {
            setValue(id, link.get(id) ?? "");
        }
        /** @type {HTMLInputElement} */ (document.getElementById("subunits")).checked = link.get("subunits") === "true";
        checkExactly(checkboxes("unit-type"), listIn(link, "unit-type"));
        update();
        checkExactly(checkboxes("person-role"), listIn(link, "person-role"));
    }
    if (link.has("columns")) {
        const columns = [...form.querySelectorAll(`[data-columns="${mode}"] input`)].map((box) => /** @type {HTMLInputElement} */ (box));
        checkExactly(columns, listIn(link, "columns"));
    }
    update();
}

/**
 * Sets the value of a field, unless it is missing or a select does not offer
 * it.
 *
 * @param {string} id The id of the field.
 * @param {string | null} value The value.
 */
function setValue(id, value) {
    const field = /** @type {HTMLInputElement | HTMLSelectElement} */ (document.getElementById(id));
    if (value === null || (field instanceof HTMLSelectElement && ![...field.options].some((option) => option.value === value))) {
        return;
    }
    field.value = value;
}

/**
 * Checks the checkboxes with the values, and unchecks the others.
 *
 * @param {HTMLInputElement[]} boxes The checkboxes.
 * @param {string[]} values The values to check.
 */
function checkExactly(boxes, values) {
    for (const box of boxes) {
        box.checked = values.includes(box.value);
    }
}

/**
 * Gives the values of a list parameter, which can be comma-separated or
 * repeated.
 *
 * @param {URLSearchParams} link The parameters.
 * @param {string} name The name of the parameter.
 * @returns {string[]} The values.
 */
function listIn(link, name) {
    return link.getAll(name).flatMap((value) => value.split(",")).map((value) => value.trim()).filter(Boolean);
}

/**
 * Says what is chosen under More options, so it shows while they are folded.
 *
 * @returns {string} For example "4 columns, daglig-leder".
 */
function describeMoreOptions() {
    const parts = [];
    if (jsonBox.checked) {
        parts.push("JSON");
    } else {
        const columns = form.querySelectorAll(`[data-columns="${mode}"] input:checked`).length;
        parts.push(`${columns} columns`);
    }
    if (mode === "organizations") {
        const roles = checkboxes("person-role").filter((box) => box.checked).map((box) => box.value);
        parts.push(roles.length > 0 ? roles.join(", ") : "the leader");
    }
    return parts.join(", ");
}

/**
 * Lists only the person roles that organizations of the chosen unit types
 * have, so the form does not offer a role that will never be found. With
 * organization numbers or a tilrettelegger role the unit types are not
 * known, so all roles are listed. A checked role that is no longer listed is
 * dropped, since it would still be sent.
 *
 * @param {string} by How organizations are found: unit-type, orgno or role.
 */
function listPersonRoles(by) {
    let roles = personRoles;
    if (by === "unit-type") {
        const chosen = checkboxes("unit-type").filter((box) => box.checked).map((box) => box.value);
        const unitTypes = chosen.length > 0 ? chosen : [defaultUnitType];
        const found = new Set(unitTypes.flatMap((unitType) => personRolesByUnitType[unitType] ?? personRoles));
        roles = personRoles.filter((role) => found.has(role));
    }

    const listed = checkboxes("person-role").map((box) => box.value);
    if (listed.join() === roles.join()) {
        return;
    }
    const selected = checkboxes("person-role").filter((box) => box.checked).map((box) => box.value);
    form.querySelector("[data-picklist=\"person-role\"] .options").replaceChildren();
    fillChecklist("person-role", roles, selected);
    filterPicklist(form.querySelector("[data-picklist=\"person-role\"]"));
}

/**
 * Gives the checkboxes with a name.
 *
 * @param {string} name The name.
 * @returns {HTMLInputElement[]} The checkboxes.
 */
function checkboxes(name) {
    return [...form.querySelectorAll(`input[type=checkbox][name="${name}"]`)].map((box) => /** @type {HTMLInputElement} */ (box));
}

/**
 * Checks the radio button with a name and value.
 *
 * @param {string} name The name.
 * @param {string} value The value.
 */
function check(name, value) {
    /** @type {HTMLInputElement} */ (form.querySelector(`input[type=radio][name="${name}"][value="${value}"]`)).checked = true;
}

/**
 * Gives the fieldset for persons, organizations or roles, whichever is
 * chosen.
 *
 * @returns {HTMLFieldSetElement} The fieldset.
 */
function activeFieldset() {
    return /** @type {HTMLFieldSetElement} */ (document.getElementById(mode));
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
            params.append(name, String(value));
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

/**
 * Gives the key a field is kept under: its id, or for a radio button without
 * one its name and value.
 *
 * @param {HTMLInputElement | HTMLSelectElement} field The field.
 * @returns {string} The key, or empty for a field that is not kept.
 */
function storageName(field) {
    if (field.id) {
        return field.id;
    }
    return field.type === "radio" ? `${field.name}=${field.value}` : "";
}

/**
 * Keeps the form in the browser: what to find, each field, and whether More
 * options is open.
 */
function save() {
    /** @type {{[key: string]: string | boolean}} */
    const fields = {};
    for (const element of form.elements) {
        if (!(element instanceof HTMLInputElement || element instanceof HTMLSelectElement)) {
            continue;
        }
        const field = element;
        const key = storageName(field);
        if (!key || field.type === "search") {
            continue;
        }
        fields[key] = field.type === "checkbox" || field.type === "radio" ? /** @type {HTMLInputElement} */ (field).checked : field.value;
    }
    localStorage.setItem(storageKey, JSON.stringify({ mode, fields, more: moreOptions.open }));
}

/**
 * Puts back the form as it was kept. It is done twice, since the person
 * roles that are listed depend on the unit types that are put back.
 */
function restore() {
    let kept;
    try {
        kept = JSON.parse(localStorage.getItem(storageKey) ?? "null");
    } catch {
        kept = null;
    }
    if (kept) {
        if (modes.includes(kept.mode)) {
            mode = kept.mode;
        }
        for (let pass = 0; pass < 2; pass++) {
            for (const element of form.elements) {
                if (!(element instanceof HTMLInputElement || element instanceof HTMLSelectElement)) {
                    continue;
                }
                const field = element;
                const value = kept.fields[storageName(field)];
                if (value === undefined) {
                    continue;
                }
                if (field.type === "checkbox" || field.type === "radio") {
                    /** @type {HTMLInputElement} */ (field).checked = Boolean(value);
                } else if (!(field instanceof HTMLSelectElement) || [...field.options].some((option) => option.value === value)) {
                    field.value = String(value);
                }
            }
            update();
        }
        moreOptions.open = Boolean(kept.more);
        // An environment that is no longer offered leaves none chosen.
        if (!form.querySelector("input[name=env]:checked")) {
            check("env", defaultEnv);
        }
    }
    update();
}
