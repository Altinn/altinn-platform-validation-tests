// Talks to testudo serve, which is served from elsewhere: config.json, next
// to the page, says where.

/**
 * The columns of a find command, from GET /options.
 *
 * @typedef {{columns: string[], defaultColumns: string[]}} CommandOptions
 */

/**
 * The choices for the form, from GET /options.
 *
 * @typedef {object} Options
 * @property {string[]} environments The environments, e.g. tt02.
 * @property {string} defaultEnv The environment chosen at first.
 * @property {CommandOptions & {vergeRoles: string[], vergeRoleNames: {[role: string]: string}}} persons The columns, and the verge roles with the names of their access packages, for find persons.
 * @property {CommandOptions & OrganizationOptions} organizations The columns and lists for find organizations.
 * @property {CommandOptions} roles The columns for find roles.
 */

/**
 * The lists for find organizations, from GET /options.
 *
 * @typedef {object} OrganizationOptions
 * @property {string[]} unitTypes The unit types, e.g. AS.
 * @property {{[unitType: string]: string}} unitTypeNames The name of each unit type.
 * @property {string} defaultUnitType The unit type searched when none is chosen.
 * @property {string[]} personRoles The person roles, e.g. daglig-leder.
 * @property {{[unitType: string]: string[]}} personRolesByUnitType The person roles organizations of each unit type have.
 * @property {string[]} organizationRoles The organization roles, e.g. regnskapsforer.
 * @property {{[organizationRole: string]: string[]}} personRolesByOrganizationRole The person roles the holders of each organization role have.
 */

// The address of testudo serve, without a trailing slash.
let apiUrl = "";

/**
 * Reads the address of testudo serve from config.json. The deploy writes the
 * address for the environment into it.
 */
export async function readApiUrl() {
    const response = await fetch("config.json");
    if (!response.ok) {
        throw new Error(`config.json answered ${response.status}`);
    }
    const config = await response.json();
    apiUrl = String(config.apiUrl || "").replace(/\/+$/, "");
}

/**
 * Gets the choices for the form: the environments, the columns of each
 * command, and the lists of unit types and roles.
 *
 * @returns {Promise<Options>} The choices from GET /options.
 */
export async function getOptions() {
    const response = await callApi("/options");
    if (!response.ok) {
        throw new Error(`GET /options answered ${response.status}`);
    }
    return response.json();
}

/**
 * Calls a find endpoint.
 *
 * @param {string} endpoint The path, e.g. /find/persons.
 * @param {URLSearchParams} params The query parameters.
 * @returns {Promise<Response>} The response.
 */
export function findParties(endpoint, params) {
    return callApi(`${endpoint}?${params}`);
}

/**
 * Gives the message in an error response, {"error": "..."}.
 *
 * @param {string} body The response body.
 * @returns {string} The message.
 */
export function errorMessage(body) {
    try {
        return JSON.parse(body).error || body;
    } catch {
        return body;
    }
}

/**
 * Sends a GET to testudo serve, and explains what to check when it cannot
 * be reached. The browser gives the same error when testudo serve is down
 * and when it does not allow this page, so both are named.
 *
 * @param {string} path The path and query, e.g. /options.
 * @returns {Promise<Response>} The response.
 */
async function callApi(path) {
    try {
        return await fetch(`${apiUrl}${path}`);
    } catch (err) {
        throw new Error(`Cannot reach testudo serve at ${apiUrl} (${err.message}). ` +
            `Check that it is running, and that it was started with --cors-origin ${location.origin}.`);
    }
}
