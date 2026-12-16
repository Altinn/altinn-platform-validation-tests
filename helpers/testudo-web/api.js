// Talks to testudo serve: config.json, next to the page, says where. On your
// own machine that is another origin, http://localhost:8080. In Azure Static
// Web Apps it is /api on the page's own origin, which the Static Web App
// passes on to testudo serve.

// The address of testudo serve, without a trailing slash.
let apiUrl = "";

/**
 * Reads the address of testudo serve from config.json. The deploy writes the
 * address it deploys to into it.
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
 * @returns {Promise<object>} The choices from GET /options.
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
 * be reached.
 *
 * On another origin, the browser gives the same error when testudo serve is
 * down and when it does not allow this page, so both are named. On the page's
 * own origin, as in Azure Static Web Apps, the error also comes when the
 * sign-in has expired: the Static Web App then sends the request on to the
 * sign-in page, which the browser does not let the page read.
 *
 * @param {string} path The path and query, e.g. /options.
 * @returns {Promise<Response>} The response.
 */
async function callApi(path) {
    try {
        return await fetch(`${apiUrl}${path}`);
    } catch (err) {
        if (apiUrl.startsWith("/")) {
            throw new Error(`Could not reach testudo serve at ${apiUrl} (${err.message}). ` +
                "Reload the page to sign in again. If that does not help, testudo serve is down.");
        }
        throw new Error(`Could not reach testudo serve at ${apiUrl} (${err.message}). ` +
            `Check that it is running, and that it was started with --cors-origin ${location.origin}.`);
    }
}
