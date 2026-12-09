// The roles in organizations as cards: the organization first, then a card
// per role group with who has each role. Made from GET /find/roles in JSON,
// and shown when an organization in the table is opened.
// Data is written with textContent, never as HTML.

import { copyable, element } from "./dom.js";

// The colour of the badge for a status; others are grey.
const statusColors = {
    "død": "danger",
    "slettet": "danger",
    "ikke i Register": "danger",
    "fratrådt": "warning",
};

// Where an organization is shown in Enhetsregisteret's test environment.
const enhetsregisteretUrl = "https://data.ppe.brreg.no/enhetsregisteret/oppslag/enheter/";

/**
 * Makes the cards for the organizations.
 *
 * @param {object[]} organizations The organizations from GET /find/roles, each with its role groups.
 * @param {function(string): Promise<object[]>} findRoles Gets the organizations with an organization number, to show who leads an organization that holds a role.
 * @returns {DocumentFragment} The cards.
 */
export function renderRoles(organizations, findRoles) {
    const fragment = document.createDocumentFragment();
    for (const organization of organizations) {
        fragment.append(organizationCard(organization), groupCards(organization.groups, findRoles));
    }
    return fragment;
}

/**
 * Makes the card about the organization: name, unit type, place, næring,
 * when it was founded, and a link to Enhetsregisteret.
 *
 * @param {object} o The organization.
 * @returns {HTMLElement} The card.
 */
function organizationCard(o) {
    const body = element("div", "card-body");
    const unitType = o.unitTypeDescription ? `${o.unitTypeDescription} (${o.unitType})` : o.unitType;
    body.append(
        element("div", "small text-body-secondary text-uppercase", `Virksomhet · ${spaced(o.organizationIdentifier)}`),
        element("h2", "h5 mt-1 mb-1", o.name || "Ukjent navn"),
        element("div", "fw-semibold", unitType),
    );
    const statuses = [...(o.statuses ?? [])];
    if (!o.party) {
        statuses.push("ikke i Register");
    }
    if (statuses.length > 0) {
        body.append(tags(statuses));
    }
    // 00.000 is næring unknown.
    const industry = o.industryCode && o.industryCode !== "00.000" ? `${o.industryCode} ${o.industryDescription ?? ""}` : "";
    body.append(fields([
        ["Sted", [o.postalArea, o.municipality].filter(Boolean).join(", ")],
        ["Næring", industry],
        ["Stiftet", o.foundedDate],
        ["Org.nr.", o.organizationIdentifier, true],
    ]));
    const link = element("a", "d-inline-block small mt-2", "Åpne i Enhetsregisteret ↗");
    link.href = enhetsregisteretUrl + encodeURIComponent(o.organizationIdentifier);
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    body.append(link);

    const card = element("section", "card mb-3");
    card.append(body);
    return card;
}

/**
 * Makes a card per role group, two side by side on wide screens.
 *
 * @param {object[]} groups The role groups.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The cards.
 */
function groupCards(groups, findRoles) {
    const row = element("div", "row row-cols-1 row-cols-xxl-2 g-3 mb-4");
    if (groups.length === 0) {
        row.append(element("p", "text-body-secondary", "Tenor har ingen roller for denne virksomheten."));
        return row;
    }
    for (const group of groups) {
        const header = element("div", "card-header d-flex justify-content-between align-items-baseline gap-2");
        const count = group.roles.length;
        header.append(
            element("span", "fw-semibold text-uppercase", group.description || group.code),
            element("span", "small text-body-secondary text-nowrap", `${count} ${count === 1 ? "rolle" : "roller"}`),
        );
        const list = element("ul", "list-group list-group-flush");
        for (const role of group.roles) {
            list.append(roleItem(group, role, findRoles));
        }
        const card = element("section", "card h-100");
        card.append(header, list);
        const column = element("div", "col");
        column.append(card);
        row.append(column);
    }
    return row;
}

/**
 * Makes the line for a role: who holds it, their identifiers and statuses.
 * A rule, e.g. who may sign, has no holder and shows its text instead.
 *
 * @param {object} group The role group.
 * @param {object} role The role.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The line.
 */
function roleItem(group, role, findRoles) {
    const holder = role.holder;
    const item = element("li", "list-group-item");
    const top = element("div", "d-flex justify-content-between align-items-baseline gap-2");
    if (!holder.partyType) {
        top.append(element("span", "fst-italic", role.text || "Ingen innehaver"));
    } else {
        const name = element("span", "fw-semibold");
        if (role.code === "LEDE") {
            const star = element("span", "text-warning me-1", "★");
            star.title = role.description;
            name.append(star);
        }
        name.append(holder.name || "Ukjent navn");
        top.append(name);
    }
    if (role.code !== group.code) {
        top.append(element("span", "small text-body-secondary text-uppercase text-end", role.description || role.code));
    }
    item.append(top);

    if (holder.partyType) {
        item.append(fields([...holderFields(holder), ["Andel", role.liabilityShare], ["Tekst", role.text]]));
    }
    const statuses = [];
    if (role.resigned) {
        statuses.push("fratrådt");
    }
    statuses.push(...holderStatuses(holder));
    if (statuses.length > 0) {
        item.append(tags(statuses));
    }
    if (holder.partyType === "organization") {
        item.append(leaderLookup(holder.identifier, findRoles));
    }
    return item;
}

/**
 * Gives the fields about a holder: the fødselsnummer and date of birth, or the
 * organization number and unit type. Technical identifiers in Register, such
 * as the user ID, are left out; Download has them.
 *
 * @param {object} holder The holder of a role.
 * @returns {Array<[string, *, boolean?]>} Label, value, and whether the value can be copied.
 */
function holderFields(holder) {
    return holder.partyType === "person"
        ? [["Fødselsnr.", holder.identifier, true], ["Født", holder.dateOfBirth]]
        : [["Org.nr.", holder.identifier, true], ["Organisasjonsform", holder.unitType]];
}

/**
 * Gives the statuses of a holder: dead or another personstatus than bosatt,
 * deleted, and missing in Register.
 *
 * @param {object} holder The holder of a role.
 * @returns {string[]} The statuses.
 */
function holderStatuses(holder) {
    const statuses = [];
    if (holder.personStatus && holder.personStatus !== "bosatt") {
        statuses.push(holder.personStatus === "doed" ? "død" : holder.personStatus);
    }
    if (holder.deleted) {
        statuses.push("slettet");
    }
    if (holder.partyType && !holder.party) {
        statuses.push("ikke i Register");
    }
    return statuses;
}

/**
 * Makes a button that looks up and shows the daglig leder of an
 * organization that holds a role, e.g. a regnskapsfører.
 *
 * @param {string} organizationNumber The organization that holds the role.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The button, replaced by the daglig leder when found.
 */
function leaderLookup(organizationNumber, findRoles) {
    const box = element("div", "mt-1");
    const button = element("button", "btn btn-link btn-sm p-0", "Vis daglig leder →");
    button.type = "button";
    button.addEventListener("click", async () => {
        button.disabled = true;
        button.textContent = "Finner daglig leder…";
        try {
            const [organization] = await findRoles(organizationNumber);
            const leader = organization?.groups
                .find((g) => g.code === "DAGL")?.roles
                .find((r) => !r.resigned && r.holder.partyType);
            if (!leader) {
                box.replaceChildren(element("span", "small text-body-secondary", "Ingen daglig leder i Tenor."));
                return;
            }
            const block = element("div", "border-top pt-2 mt-1");
            block.append(
                element("div", "small text-body-secondary text-uppercase", "Daglig leder"),
                element("div", "fw-semibold", leader.holder.name || "Ukjent navn"),
                fields(holderFields(leader.holder)),
            );
            const statuses = holderStatuses(leader.holder);
            if (statuses.length > 0) {
                block.append(tags(statuses));
            }
            box.replaceChildren(block);
        } catch (err) {
            box.replaceChildren(element("span", "small text-danger", `Kunne ikke finne daglig leder: ${err.message}`));
        }
    });
    box.append(button);
    return box;
}

/**
 * Makes a list of labels and values. Empty values are left out.
 *
 * @param {Array<[string, *, boolean?]>} rows Label, value, and whether the value can be copied.
 * @returns {HTMLElement} The list.
 */
function fields(rows) {
    const list = element("dl", "fields small mb-0 mt-2");
    for (const [label, value, canCopy] of rows) {
        if (value === undefined || value === null || value === "") {
            continue;
        }
        const text = String(value);
        const dd = element("dd", "mb-0");
        dd.append(canCopy ? copyable(text, label, "font-monospace") : text);
        list.append(element("dt", "fw-normal text-body-secondary", label), dd);
    }
    return list;
}

/**
 * Makes badges for statuses, e.g. fratrådt or konkurs: red for a party that
 * cannot be used, yellow for a role that is over, grey for the rest.
 *
 * @param {string[]} texts The statuses.
 * @returns {HTMLElement} The badges.
 */
function tags(texts) {
    const box = element("div", "d-flex flex-wrap gap-1 mt-2");
    for (const text of texts) {
        box.append(element("span", `badge text-bg-${statusColors[text] ?? "secondary"} text-uppercase`, text));
    }
    return box;
}

/**
 * Writes an organization number in groups of three, e.g. 314 144 201.
 *
 * @param {string} organizationNumber The organization number.
 * @returns {string} The organization number with spaces.
 */
function spaced(organizationNumber) {
    return organizationNumber.replace(/^(\d{3})(\d{3})(\d{3})$/, "$1 $2 $3");
}
