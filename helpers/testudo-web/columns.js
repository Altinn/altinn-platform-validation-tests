// The columns as the page shows them. The page is a GUI first, so it names
// the columns people look for and checks only those at first. All of them
// are under Teknisk, with the names testudo uses. Copy and Download keep
// testudo's names, as the CLI gives them, and every column asked for.

// What the page calls a column, by testudo's name for it.
const labels = {
    personIdentifier: "Fødselsnummer",
    ssn: "Fødselsnummer",
    organizationIdentifier: "Organisasjonsnummer",
    displayName: "Navn",
    lastName: "Etternavn",
    firstName: "Fornavn",
    unitType: "Organisasjonsform",
    personRole: "ER-rolle",
    organizationRole: "Rolle i en annen enhet",
    dateOfDeath: "Dødsdato",
};

// The columns checked at first, where the page differs from testudo's
// defaults.
const defaultColumns = {
    persons: ["personIdentifier", "displayName"],
    // The person each organization comes with, and the party for Download.
    organizations: ["organizationIdentifier", "displayName", "partyId", "partyUuid", "personRole", "ssn"],
};

// Columns about another party than the row's, by the start of their names,
// and what the page calls that party: e.g. roleInDisplayName is the name of
// the enhet a role is registered in.
const prefixes = { roleIn: "Registrert hos", hovedenhet: "Hovedenhet" };

// Columns that are for export, not for reading: the party IDs and UUIDs, e.g.
// partyUuid, wardPartyUuid and hovedenhetPartyId. They are left out of the
// table, but Copy and Download have them.
const exportOnly = /party(Id|Uuid)$/i;

/**
 * Tells whether a column is shown in the table.
 *
 * @param {string} name testudo's name for the column.
 * @returns {boolean} Whether the table shows it.
 */
export function shownInTable(name) {
    return !exportOnly.test(name);
}

/**
 * Tells whether a column of persons describes a verge's ward, and so only
 * has values when verges are found: the ward columns, vergemaalType and
 * vergeRoles.
 *
 * @param {string} name testudo's name for the column.
 * @returns {boolean} Whether it is about the ward.
 */
export function isVergeColumn(name) {
    return name.startsWith("ward") || name === "vergemaalType" || name === "vergeRoles";
}

/**
 * Gives what the page calls a column.
 *
 * @param {string} name testudo's name for the column.
 * @returns {string} The name to show.
 */
export function columnLabel(name) {
    for (const [prefix, party] of Object.entries(prefixes)) {
        if (name.startsWith(prefix) && name.length > prefix.length) {
            const own = name[prefix.length].toLowerCase() + name.slice(prefix.length + 1);
            return `${party}: ${lowerFirst(labels[own] ?? own)}`;
        }
    }
    return labels[name] ?? name;
}

/**
 * Writes a name in lower case after a colon, but keeps an abbreviation such
 * as ER-rolle as it is.
 *
 * @param {string} text The name.
 * @returns {string} The name.
 */
function lowerFirst(text) {
    return /^[A-ZÆØÅ]{2}/.test(text) ? text : text[0].toLowerCase() + text.slice(1);
}

/**
 * Gives the columns of the table: which of testudo's columns each shows, and
 * its name. Columns for export only are left out, and identifiers are
 * marked, to be shown in monospace.
 *
 * @param {string[]} header testudo's names for the columns, in order.
 * @returns {Array<{label: string, columns: number[], identifier: boolean, role: boolean}>} The columns, with the index of testudo's column each shows.
 */
export function tableColumns(header) {
    return header.flatMap((name, i) => shownInTable(name)
        ? [{
            label: columnLabel(name),
            columns: [i],
            identifier: /(Identifier|Id|Uuid|Ssn)$|^ssn$/.test(name),
            role: /(Role|^personRole|^organizationRole)$/.test(name),
        }]
        : []);
}

/**
 * Gives the columns checked at first.
 *
 * @param {string} mode persons or organizations.
 * @param {string[]} testudoDefaults testudo's default columns, from GET /options.
 * @returns {string[]} The columns to check.
 */
export function defaultColumnsFor(mode, testudoDefaults) {
    return defaultColumns[mode] ?? testudoDefaults;
}
