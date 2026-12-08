// Talks to testudo serve, which is served from elsewhere: config.json, next
// to the page, says where.

// The address of testudo serve, without a trailing slash.
let apiUrl = "";

/**
 * Reads the address of testudo serve from config.json. The deploy writes the
 * address for the environment into it.
 */
export async function readApiUrl() {
    const response = await fetch("config.json");
    if (!response.ok) {
        throw new Error(`config.json svarte ${response.status}`);
    }
    const config = await response.json();
    apiUrl = String(config.apiUrl || "").replace(/\/+$/, "");
}

/**
 * Gets the choices for the form: the environments, the columns of each
 * command, and the lists of unit types and roles.
 *
 * @returns {Promise<object>} The choices from GET /options.
 */
export async function getOptions() {
    const response = await callApi("/options");
    if (!response.ok) {
        throw new Error(`GET /options svarte ${response.status}`);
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
        throw new Error(`Får ikke kontakt med testudo serve på ${apiUrl} (${err.message}). ` +
            `Sjekk at den kjører, og at den ble startet med --cors-origin ${location.origin}.`);
    }
}
