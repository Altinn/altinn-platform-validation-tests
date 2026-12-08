// The columns as the page shows them. The page is a GUI first, so it names
// the columns people look for and checks only those at first. All of them
// are under Teknisk, with the names testudo uses. Copy and Download keep
// testudo's names, as the CLI gives them, and every column asked for.

// What the page calls a column, by testudo's name for it.
const labels = {
    personIdentifier: "Fødselsnummer",
    organizationIdentifier: "Organisasjonsnummer",
    displayName: "Navn",
    vergemaalType: "Vergemålstype",
    vergeRoles: "Vergeroller",
};

// The columns checked at first, where the page differs from testudo's
// defaults.
const defaultColumns = {
    persons: ["personIdentifier", "displayName"],
};

// Columns of organizations that are for export, not for reading: the party
// IDs and UUIDs, e.g. partyUuid and hovedenhetPartyId. They are left out of
// the table, but Copy and Download have them.
const exportOnly = { organizations: /party(Id|Uuid)$/i };

/**
 * Tells whether a column is shown in the table.
 *
 * @param {string} mode persons or organizations.
 * @param {string} name testudo's name for the column.
 * @returns {boolean} Whether the table shows it.
 */
export function shownInTable(mode, name) {
    return !exportOnly[mode]?.test(name);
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
 * Gives what the page calls a column. A search for verges finds pairs of a
 * verge and a ward (vergehaver): the person asked for, the verge or the
 * ward, gets the plain names, and the other one is named as Verge or
 * Vergehaver.
 *
 * @param {string} name testudo's name for the column.
 * @param {string} [vergeRelation] is for persons who are verges, has for persons who have one, or empty.
 * @returns {string} The name to show.
 */
export function columnLabel(name, vergeRelation = "") {
    const ward = name.startsWith("ward");
    if (!vergeRelation || (isVergeColumn(name) && !ward)) {
        return labels[name] ?? name;
    }
    // e.g. wardDisplayName is the ward's displayName.
    const own = ward ? name[4].toLowerCase() + name.slice(5) : name;
    const label = labels[own] ?? own;
    if (vergeRelation === "is") {
        return ward ? `Vergehaver: ${label}` : label;
    }
    return ward ? label : `Verge: ${label}`;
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
