// The columns as the page shows them. The page is a GUI first, so it names
// the columns people look for and checks only those at first. All of them
// are under Teknisk, with the names testudo uses. Copy and Download keep
// testudo's names, as the CLI gives them, and every column asked for.

// What the page calls a column, by testudo's name for it.
const labels = {
    personIdentifier: "Fødselsnummer",
    organizationIdentifier: "Organisasjonsnummer",
    displayName: "Navn",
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
 * Gives what the page calls a column.
 *
 * @param {string} name testudo's name for the column.
 * @returns {string} The name to show.
 */
export function columnLabel(name) {
    return labels[name] ?? name;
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
