// The roles in organizations as cards: the organization first, then a card
// per role group with who has each role. Made from GET /find/roles in JSON,
// and shown when an organization in the table is opened.
// Data is written with textContent, never as HTML.

// The colour of the tag for a status; others are neutral.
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
    const card = element("section", "ds-card org-card");
    card.dataset.color = "neutral";
    const unitType = o.unitTypeDescription ? `${o.unitTypeDescription} (${o.unitType})` : o.unitType;
    card.append(
        element("p", "overline", `Virksomhet · ${spaced(o.organizationIdentifier)}`),
        element("h3", "head", o.name || "Ukjent navn"),
        element("p", "unit-type", unitType),
    );
    const statuses = [...(o.statuses ?? [])];
    if (!o.party) {
        statuses.push("ikke i Register");
    }
    if (statuses.length > 0) {
        card.append(tags(statuses));
    }
    // 00.000 is næring unknown.
    const industry = o.industryCode && o.industryCode !== "00.000" ? `${o.industryCode} ${o.industryDescription ?? ""}` : "";
    card.append(fields([
        ["Sted", [o.postalArea, o.municipality].filter(Boolean).join(", ")],
        ["Næring", industry],
        ["Stiftet", o.foundedDate],
        ["Org.nr.", o.organizationIdentifier, true],
    ]));
    const link = element("a", "ds-link", "Åpne i Enhetsregisteret ↗");
    link.href = enhetsregisteretUrl + encodeURIComponent(o.organizationIdentifier);
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    card.append(link);
    return card;
}

/**
 * Makes a card per role group, side by side when there is room.
 *
 * @param {object[]} groups The role groups.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The cards.
 */
function groupCards(groups, findRoles) {
    const grid = element("div", "role-groups");
    if (groups.length === 0) {
        grid.append(element("p", "subtle", "Tenor har ingen roller for denne virksomheten."));
        return grid;
    }
    for (const group of groups) {
        const header = element("div", "role-group-head");
        const count = group.roles.length;
        header.append(
            element("span", "name", group.description || group.code),
            element("span", "small subtle", `${count} ${count === 1 ? "rolle" : "roller"}`),
        );
        const list = element("ul", "role-list");
        for (const role of group.roles) {
            list.append(roleItem(group, role, findRoles));
        }
        const card = element("section", "ds-card role-group");
        card.dataset.color = "neutral";
        card.append(header, list);
        grid.append(card);
    }
    return grid;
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
    const item = element("li", "");
    const top = element("div", "role-top");
    if (!holder.partyType) {
        top.append(element("span", "subtle", role.text || "Ingen innehaver"));
    } else {
        const name = element("span", "holder");
        if (role.code === "LEDE") {
            const star = element("span", "star", "★");
            star.title = role.description;
            name.append(star);
        }
        name.append(holder.name || "Ukjent navn");
        top.append(name);
    }
    if (role.code !== group.code) {
        top.append(element("span", "overline", role.description || role.code));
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
    const box = element("div", "leader-lookup");
    const button = element("button", "inline-button", "Vis daglig leder →");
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
                box.replaceChildren(element("span", "small subtle", "Ingen daglig leder i Tenor."));
                return;
            }
            const block = element("div", "leader");
            block.append(
                element("p", "overline", "Daglig leder"),
                element("p", "holder", leader.holder.name || "Ukjent navn"),
                fields(holderFields(leader.holder)),
            );
            const statuses = holderStatuses(leader.holder);
            if (statuses.length > 0) {
                block.append(tags(statuses));
            }
            box.replaceChildren(block);
        } catch (err) {
            box.replaceChildren(element("span", "small error-text", `Kunne ikke finne daglig leder: ${err.message}`));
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
    const list = element("dl", "fields");
    for (const [label, value, copyable] of rows) {
        if (value === undefined || value === null || value === "") {
            continue;
        }
        const text = String(value);
        const dd = element("dd", "");
        dd.append(element("span", copyable ? "mono" : "", text));
        if (copyable) {
            dd.append(copyButton(text, label));
        }
        list.append(element("dt", "", label), dd);
    }
    return list;
}

/**
 * Makes a button that copies a value.
 *
 * @param {string} value The value.
 * @param {string} label What the value is, for screen readers.
 * @returns {HTMLButtonElement} The button.
 */
export function copyButton(value, label) {
    const button = element("button", "inline-button", "Kopier");
    button.type = "button";
    button.setAttribute("aria-label", `Kopier ${label}`);
    button.addEventListener("click", async () => {
        try {
            await navigator.clipboard.writeText(value);
            button.textContent = "Kopiert";
        } catch {
            button.textContent = "Kunne ikke kopiere";
        }
        setTimeout(() => button.textContent = "Kopier", 1500);
    });
    return button;
}

/**
 * Makes tags for statuses, e.g. fratrådt or konkurs: red for a party that
 * cannot be used, yellow for a role that is over, grey for the rest.
 *
 * @param {string[]} texts The statuses.
 * @returns {HTMLElement} The tags.
 */
function tags(texts) {
    const box = element("div", "tags");
    for (const text of texts) {
        const tag = element("span", "ds-tag", text);
        tag.dataset.color = statusColors[text] ?? "neutral";
        box.append(tag);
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

/**
 * Makes an element with classes and text.
 *
 * @param {string} tag The tag, e.g. div.
 * @param {string} className The classes.
 * @param {string} [text] The text.
 * @returns {HTMLElement} The element.
 */
function element(tag, className, text) {
    const e = document.createElement(tag);
    if (className) {
        e.className = className;
    }
    if (text !== undefined) {
        e.textContent = text;
    }
    return e;
}
