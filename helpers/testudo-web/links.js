// Links to Altinn for test data, in the environment it was found in.
// The addresses are those the tests in this repository use.

// Access Management's web pages (am.ui) in each environment, as in
// K6/example_env.
const accessManagementUrls = {
    at22: "https://am.ui.at22.altinn.cloud",
    at23: "https://am.ui.at23.altinn.cloud",
    tt02: "https://am.ui.tt02.altinn.no",
    yt01: "https://am.ui.yt01.altinn.cloud",
};

// The arbeidsflate in each environment, as in K6/browser/arbeidsflate and the
// Playwright config. at22 has none there.
const arbeidsflateUrls = {
    at23: "https://af.at23.altinn.cloud",
    tt02: "https://af.tt02.altinn.no",
    yt01: "https://af.yt01.altinn.cloud",
};

// Where ttd's apps are in each environment, as in the Playwright config.
const appsUrls = {
    at23: "https://ttd.apps.at23.altinn.cloud/ttd",
    tt02: "https://ttd.apps.tt02.altinn.no/ttd",
};

/**
 * Gives a page in Access Management's web pages.
 *
 * @param {string} env The environment, e.g. tt02.
 * @param {string} path The page under /accessmanagement/ui, e.g. users.
 * @returns {string} The address, or empty for an environment without one.
 */
export function accessManagementUrl(env, path) {
    const base = accessManagementUrls[env];
    return base ? `${base}/accessmanagement/ui/${path}` : "";
}

/**
 * Gives the arbeidsflate.
 *
 * @param {string} env The environment, e.g. tt02.
 * @returns {string} The address, or empty for an environment without one.
 */
export function arbeidsflateUrl(env) {
    return arbeidsflateUrls[env] ?? "";
}

/**
 * Gives where ttd's apps are, without a trailing slash.
 *
 * @param {string} env The environment, e.g. tt02.
 * @returns {string} The address, or empty for an environment without one.
 */
export function appsUrl(env) {
    return appsUrls[env] ?? "";
}

/**
 * Gives the links to a vergemål in Access Management: for the verge, the
 * fullmakter received from the ward, and for the ward, the overview of
 * fullmakter given, both at the vergemål.
 *
 * @param {string} env The environment, e.g. tt02.
 * @param {string} wardPartyUuid The ward's party UUID.
 * @returns {{verge: string, ward: string} | null} The links, or null for an environment without them.
 */
export function guardianshipLinks(env, wardPartyUuid) {
    if (!accessManagementUrls[env]) {
        return null;
    }
    return {
        verge: `${accessManagementUrl(env, "received-from")}/${encodeURIComponent(wardPartyUuid)}#guardianships`,
        ward: `${accessManagementUrl(env, "poa-overview")}#guardianships`,
    };
}
