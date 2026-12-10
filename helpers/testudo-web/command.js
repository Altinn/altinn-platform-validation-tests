// The testudo command that does the same as the form, so the page also helps
// write recipes for the command line.

/**
 * Writes the testudo command that does the same as the query parameters.
 * Each parameter is the flag with the same name, and a boolean that is true
 * is the flag without a value.
 *
 * @param {string} name The command, e.g. find persons.
 * @param {URLSearchParams} params The query parameters.
 * @returns {string} The command.
 */
export function commandLine(name, params) {
    const parts = ["testudo", name];
    for (const flag of new Set(params.keys())) {
        const value = params.getAll(flag).join(",");
        parts.push(value === "true" ? `--${flag}` : `--${flag} ${quote(value)}`);
    }
    return parts.join(" ");
}

/**
 * Quotes a value for the shell when it needs it.
 *
 * @param {string} value The value.
 * @returns {string} The value, quoted if needed.
 */
function quote(value) {
    return /^[\w.,:/-]+$/.test(value) ? value : `'${value.replaceAll("'", "'\\''")}'`;
}
