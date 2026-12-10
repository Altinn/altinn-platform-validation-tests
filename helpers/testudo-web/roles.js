// The roles in organizations as cards: the organization first, then a card
// per role group with who has each role. Made from GET /find/roles in JSON:
// each organization is its document in Enhetsregisteret from Tenor, with
// rollegrupper as Tenor has them. Each role has its holder in person or
// virksomhet, as in Enhetsregisteret, with the person's document in
// Folkeregisteret or the organization's in Enhetsregisteret, and the party in
// Register under party. Data is written with textContent, never
// as HTML.

// Where an organization is shown in Enhetsregisteret's test environment.
const enhetsregisteretUrl = "https://data.ppe.brreg.no/enhetsregisteret/oppslag/enheter/";

/**
 * Makes the cards for the organizations.
 *
 * @param {object[]} organizations The organizations from GET /find/roles.
 * @param {function(string): Promise<object[]>} findRoles Gets the organizations with an organization number, to show who leads an organization that holds a role.
 * @returns {DocumentFragment} The cards.
 */
export function renderRoles(organizations, findRoles) {
    const fragment = document.createDocumentFragment();
    for (const organization of organizations) {
        fragment.append(organizationCard(organization), groupCards(groupsOf(organization), findRoles));
    }
    return fragment;
}

/**
 * Counts the roles in the organizations.
 *
 * @param {object[]} organizations The organizations from GET /find/roles.
 * @returns {number} The number of roles.
 */
export function roleCount(organizations) {
    return organizations.reduce((sum, o) => sum + (o.rollegrupper ?? []).reduce((n, g) => n + (g.roller ?? []).length, 0), 0);
}

/**
 * Gives the role groups of an organization for the cards. Tenor can split a
 * group in several, e.g. one per daglig leder, so groups with the same code
 * are put together, in the order they first come in. A role without a type
 * is a rule, e.g. who may sign, and gets the group's code, description and
 * free text.
 *
 * @param {object} o The organization.
 * @returns {Array<{code: string, description: string, roles: object[]}>} The groups, each role with code, description, text, resigned, share, identifier, kind and holder.
 */
function groupsOf(o) {
    const groups = [];
    const byCode = new Map();
    for (const g of o.rollegrupper ?? []) {
        const code = g.type?.kode ?? "";
        let group = byCode.get(code);
        if (!group) {
            group = { code, description: g.type?.beskrivelse ?? "", roles: [] };
            byCode.set(code, group);
            groups.push(group);
        }
        for (const r of g.roller ?? []) {
            const rule = !r.type?.kode;
            const person = r.person?.foedselsnummer;
            group.roles.push({
                code: rule ? group.code : r.type.kode,
                description: rule ? group.description : r.type.beskrivelse,
                text: rule ? fritekst(g.fritekst) : "",
                resigned: r.fratraadt === "J",
                share: (r.ansvarsandel ?? "").trim(),
                identifier: person || r.virksomhet?.organisasjonsnummer || "",
                kind: person ? "person" : r.virksomhet?.organisasjonsnummer ? "organization" : "",
                holder: person ? r.person : r.virksomhet,
            });
        }
    }
    return groups;
}

/**
 * Joins the free text entries of a group, e.g. "Styret i fellesskap".
 *
 * @param {Array<{plassering?: string, tekst?: string}>} entries The entries.
 * @returns {string} The texts, joined by "; ".
 */
function fritekst(entries) {
    return (entries ?? [])
        .flatMap((e) => [e.plassering, e.tekst])
        .map((t) => (t ?? "").split(/\s+/).filter(Boolean).join(" "))
        .filter(Boolean)
        .join("; ");
}

/**
 * Gives the current entry in a list in Folkeregisteret, which keeps earlier
 * values too, or the first when none is marked current.
 *
 * @param {object[]} [entries] The entries, e.g. navn.
 * @returns {object|undefined} The entry.
 */
function current(entries) {
    return entries?.find((e) => e.erGjeldende) ?? entries?.[0];
}

/**
 * Gives the statuses Enhetsregisteret has set for an organization.
 *
 * @param {object} o The organization's document.
 * @returns {string[]} The statuses, e.g. konkurs.
 */
function enhetStatuses(o) {
    return [
        [o.slettetIEnhetsregisteret, "slettet"],
        [o.konkurs, "konkurs"],
        [o.underAvvikling, "under avvikling"],
        [o.underTvangsavviklingEllerTvangsopplosning, "under tvangsavvikling"],
    ].filter(([value]) => value === "J").map(([, status]) => status);
}

/**
 * Gives the first næringskode of an organization at its most detailed level.
 *
 * @param {object} o The organization's document.
 * @returns {object|undefined} The næringskode, with kode and beskrivelse.
 */
function industryOf(o) {
    let best;
    for (const n of o.naeringskoder ?? []) {
        if (!n.kode) {
            continue;
        }
        if (!best || n.rekkefolge < best.rekkefolge || (n.rekkefolge === best.rekkefolge && n.nivaa > best.nivaa)) {
            best = n;
        }
    }
    return best;
}

/**
 * Makes the card about the organization: name, unit type, place, næring,
 * when it was founded, its party in Register, and a link to
 * Enhetsregisteret.
 *
 * @param {object} o The organization.
 * @returns {HTMLElement} The card.
 */
function organizationCard(o) {
    const body = element("div", "card-body");
    const form = o.organisasjonsform ?? {};
    const unitType = form.beskrivelse ? `${form.beskrivelse} (${form.kode})` : form.kode;
    body.append(
        element("div", "small text-body-secondary text-uppercase", `Organization · ${spaced(o.organisasjonsnummer ?? "")}`),
        element("h2", "h5 mt-1 mb-1", o.navn || "Unknown name"),
        element("div", "fw-semibold", unitType ?? ""),
    );
    const statuses = enhetStatuses(o);
    if (!o.party) {
        statuses.push("not in Register");
    }
    if (statuses.length > 0) {
        body.append(tags(statuses));
    }
    // The forretningsadresse, or the postadresse when it has no place.
    const address = o.forretningsadresse?.poststed || o.forretningsadresse?.kommune ? o.forretningsadresse : o.postadresse;
    // 00.000 is næring unknown.
    const naeringskode = industryOf(o);
    const industry = naeringskode && naeringskode.kode !== "00.000" ? `${naeringskode.kode} ${naeringskode.beskrivelse ?? ""}` : "";
    body.append(fields([
        ["Place", [address?.poststed, address?.kommune].filter(Boolean).join(", ")],
        ["Næring", industry],
        ["Founded", o.stiftelsesdato],
        ["Org. no.", o.organisasjonsnummer, true],
        ["Party UUID", o.party?.partyUuid, true],
        ["Party ID", o.party?.partyId],
    ]));
    const link = element("a", "d-inline-block small mt-2", "Open in Enhetsregisteret →");
    link.href = enhetsregisteretUrl + encodeURIComponent(o.organisasjonsnummer ?? "");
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
 * @param {Array<{code: string, description: string, roles: object[]}>} groups The role groups, from groupsOf.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The cards.
 */
function groupCards(groups, findRoles) {
    const row = element("div", "row row-cols-1 row-cols-xxl-2 g-3 mb-4");
    if (groups.length === 0) {
        row.append(element("p", "text-body-secondary", "Tenor has no roles for this organization."));
        return row;
    }
    for (const group of groups) {
        const header = element("div", "card-header d-flex justify-content-between align-items-baseline gap-2");
        const count = group.roles.length;
        header.append(
            element("span", "fw-semibold text-uppercase", group.description || group.code),
            element("span", "small text-body-secondary text-nowrap", `${count} ${count === 1 ? "role" : "roles"}`),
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
 * @param {object} group The role group, from groupsOf.
 * @param {object} role The role, from groupsOf.
 * @param {function(string): Promise<object[]>} findRoles See renderRoles.
 * @returns {HTMLElement} The line.
 */
function roleItem(group, role, findRoles) {
    const item = element("li", "list-group-item");
    const top = element("div", "d-flex justify-content-between align-items-baseline gap-2");
    if (!role.kind) {
        top.append(element("span", "fst-italic", role.text || "No holder"));
    } else {
        const name = element("span", "fw-semibold");
        if (role.code === "LEDE") {
            const star = element("span", "text-warning me-1", "★");
            star.title = role.description;
            name.append(star);
        }
        name.append(holderName(role) || "Unknown name");
        top.append(name);
    }
    if (role.code !== group.code) {
        top.append(element("span", "small text-body-secondary text-uppercase text-end", role.description || role.code));
    }
    item.append(top);

    if (role.kind) {
        item.append(fields([...holderFields(role), ["Share", role.share]]));
    }
    const statuses = [];
    if (role.resigned) {
        statuses.push("resigned");
    }
    statuses.push(...holderStatuses(role));
    if (statuses.length > 0) {
        item.append(tags(statuses));
    }
    if (role.kind === "organization") {
        item.append(leaderLookup(role.identifier, findRoles));
    }
    return item;
}

/**
 * Gives the name of the holder of a role: a person's current name in
 * Folkeregisteret or an organization's in Enhetsregisteret, and the
 * displayName in Register when Tenor does not have the holder.
 *
 * @param {object} role The role, from groupsOf.
 * @returns {string} The name, or empty text.
 */
function holderName(role) {
    const h = role.holder;
    if (!h) {
        return "";
    }
    const navn = role.kind === "person" ? current(h.navn) : undefined;
    const name = navn ? [navn.fornavn, navn.mellomnavn, navn.etternavn].filter(Boolean).join(" ") : h.navn;
    return (typeof name === "string" && name.trim() ? name : h.party?.displayName ?? "").split(/\s+/).filter(Boolean).join(" ");
}

/**
 * Gives the fields about the holder of a role: identifier, date of birth or
 * unit type, and the party in Register.
 *
 * @param {object} role The role, from groupsOf.
 * @returns {Array<[string, *, boolean?]>} Label, value, and whether the value can be copied.
 */
function holderFields(role) {
    const h = role.holder;
    const rows = role.kind === "person"
        ? [["Fødselsnr", role.identifier, true], ["Born", current(h?.foedsel)?.foedselsdato ?? h?.party?.dateOfBirth]]
        : [["Org. no.", role.identifier, true], ["Unit type", h?.organisasjonsform?.kode]];
    rows.push(["User ID", h?.party?.user?.userId, true], ["Party UUID", h?.party?.partyUuid, true]);
    return rows;
}

/**
 * Gives the statuses of the holder of a role: dead or another personstatus
 * than bosatt, slettet, and missing in Register.
 *
 * @param {object} role The role, from groupsOf.
 * @returns {string[]} The statuses.
 */
function holderStatuses(role) {
    const h = role.holder;
    const statuses = [];
    const status = role.kind === "person" ? current(h?.status)?.status : undefined;
    if (status && status !== "bosatt") {
        statuses.push(status === "doed" ? "dead" : status);
    }
    if (role.kind === "organization" && h?.slettetIEnhetsregisteret === "J") {
        statuses.push("deleted");
    }
    if (role.kind && !h?.party) {
        statuses.push("not in Register");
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
    const button = element("button", "btn btn-link btn-sm p-0", "Show daglig leder →");
    button.type = "button";
    button.addEventListener("click", async () => {
        button.disabled = true;
        button.textContent = "Finding the daglig leder…";
        try {
            const [organization] = await findRoles(organizationNumber);
            const leader = organization && groupsOf(organization)
                .find((g) => g.code === "DAGL")?.roles
                .find((r) => !r.resigned && r.kind);
            if (!leader) {
                box.replaceChildren(element("span", "small text-body-secondary", "No daglig leder in Tenor."));
                return;
            }
            const block = element("div", "border-top pt-2 mt-1");
            block.append(
                element("div", "small text-body-secondary text-uppercase", "Daglig leder"),
                element("div", "fw-semibold", holderName(leader) || "Unknown name"),
                fields(holderFields(leader)),
            );
            const statuses = holderStatuses(leader);
            if (statuses.length > 0) {
                block.append(tags(statuses));
            }
            box.replaceChildren(block);
        } catch (err) {
            box.replaceChildren(element("span", "small text-danger", `Could not find the daglig leder: ${err.message}`));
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
    for (const [label, value, copyable] of rows) {
        if (value === undefined || value === null || value === "") {
            continue;
        }
        const text = String(value);
        const dd = element("dd", "mb-0");
        dd.append(element("span", copyable ? "font-monospace" : "", text));
        if (copyable) {
            dd.append(copyButton(text, label));
        }
        list.append(element("dt", "fw-normal text-body-secondary", label), dd);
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
function copyButton(value, label) {
    const button = element("button", "btn btn-link btn-sm p-0 ms-2 align-baseline", "Copy");
    button.type = "button";
    button.setAttribute("aria-label", `Copy ${label}`);
    button.addEventListener("click", async () => {
        try {
            await navigator.clipboard.writeText(value);
            button.textContent = "Copied";
        } catch {
            button.textContent = "Could not copy";
        }
        setTimeout(() => button.textContent = "Copy", 1500);
    });
    return button;
}

/**
 * Makes badges for statuses, e.g. resigned or konkurs.
 *
 * @param {string[]} texts The statuses.
 * @returns {HTMLElement} The badges.
 */
function tags(texts) {
    const box = element("div", "d-flex flex-wrap gap-1 mt-2");
    for (const text of texts) {
        box.append(element("span", "badge text-bg-secondary text-uppercase", text));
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
