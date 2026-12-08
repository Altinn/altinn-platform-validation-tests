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
 * verge and a ward (vergehaver), so the columns say which of them they are
 * about: Verge or Har verge.
 *
 * @param {string} name testudo's name for the column.
 * @param {boolean} [verges] Whether verges were found.
 * @returns {string} The name to show.
 */
export function columnLabel(name, verges = false) {
    const ward = name.startsWith("ward");
    if (!verges || (isVergeColumn(name) && !ward)) {
        return labels[name] ?? name;
    }
    // e.g. wardDisplayName is the ward's displayName.
    const own = ward ? name[4].toLowerCase() + name.slice(5) : name;
    return `${ward ? "Har verge" : "Verge"}: ${labels[own] ?? own}`;
}

/**
 * Gives the columns of the table: which of testudo's columns each shows, and
 * its name and icon. Columns for export only are left out. When verges were
 * found, the fødselsnummer and name of the verge are one column, Verge, and
 * those of the ward another, Har verge, written "fødselsnummer, name".
 *
 * @param {string} mode persons or organizations.
 * @param {string[]} header testudo's names for the columns, in order.
 * @param {boolean} verges Whether verges were found.
 * @returns {Array<{label: string, icon?: string, columns: number[]}>} The columns, with the indexes of testudo's columns they show.
 */
export function tableColumns(mode, header, verges) {
    const shown = header.flatMap((name, i) => shownInTable(mode, name) ? [i] : []);
    if (!verges) {
        return shown.map((i) => ({ label: columnLabel(header[i]), columns: [i] }));
    }
    const pairs = [
        { label: "Verge", icon: "shield-check", names: ["personIdentifier", "displayName"] },
        { label: "Har verge", icon: "person", names: ["wardPersonIdentifier", "wardDisplayName"] },
    ];
    const combined = pairs
        .map(({ label, icon, names }) => ({ label, icon, columns: shown.filter((i) => names.includes(header[i])) }))
        .filter((column) => column.columns.length > 0);
    const used = combined.flatMap((column) => column.columns);
    const rest = shown.filter((i) => !used.includes(i)).map((i) => ({ label: columnLabel(header[i], true), columns: [i] }));
    return [...combined, ...rest];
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
