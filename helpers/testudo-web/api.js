// Talks to testudo serve: config.json, next to the page, says where. On your
// own machine that is another origin, http://localhost:8080. In Azure Static
// Web Apps it is /api on the page's own origin, which the Static Web App
// passes on to testudo serve.

// The address of testudo serve, without a trailing slash.
let apiUrl = "";

// In Azure, Container Apps stops testudo serve when nobody has called it for
// 5 minutes, and starts it again on the next request, which waits meanwhile.
const STOPS_AFTER_MS = 5 * 60 * 1000;

// GET /options answers at once when testudo serve runs, so a longer wait for
// it is testudo serve starting.
const STARTING_AFTER_MS = 1000;

// When testudo serve last answered, from Date.now(), or null before it has.
// Date.now() goes on while the computer sleeps, which performance.now() does
// not in every browser.
let lastAnswer = null;

// Told with true when a request waits for testudo serve to start, and with
// false when the wait is over.
let startingListener = () => {};

/**
 * Sets what is told when a request waits for testudo serve to start.
 *
 * @param {function(boolean): void} listener Called with true when the wait has
 * gone on for a second, and with false when it is over.
 */
export function onStarting(listener) {
    startingListener = listener;
}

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
    const response = await callOptions();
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
export async function findParties(endpoint, params) {
    if (mayBeStopped()) {
        // GET /options wakes testudo serve first, so the page says it is
        // starting only while it is, and not while a find is just slow.
        await callOptions();
    }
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
 * Tells whether testudo serve may have stopped: it has not answered this page
 * for 5 minutes, or not yet. Someone else may have kept it running.
 *
 * @returns {boolean} Whether it may have stopped.
 */
function mayBeStopped() {
    return lastAnswer === null || Date.now() - lastAnswer > STOPS_AFTER_MS;
}

/**
 * Calls GET /options, and tells the starting listener when the answer takes
 * so long that testudo serve must be starting.
 *
 * @returns {Promise<Response>} The response.
 */
async function callOptions() {
    const timer = setTimeout(() => startingListener(true), STARTING_AFTER_MS);
    try {
        return await callApi("/options");
    } finally {
        clearTimeout(timer);
        startingListener(false);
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
        const response = await fetch(`${apiUrl}${path}`);
        lastAnswer = Date.now();
        return response;
    } catch (err) {
        if (apiUrl.startsWith("/")) {
            throw new Error(`Could not reach testudo serve at ${apiUrl} (${err.message}). ` +
                "Reload the page to sign in again. If that does not help, testudo serve is down.");
        }
        throw new Error(`Could not reach testudo serve at ${apiUrl} (${err.message}). ` +
            `Check that it is running, and that it was started with --cors-origin ${location.origin}.`);
    }
}
