// Links to Altinn for test data, in the environment it was found in.

// Access Management's web pages (am.ui) in each environment, as in
// K6/example_env.
const accessManagementUrls = {
    at22: "https://am.ui.at22.altinn.cloud",
    at23: "https://am.ui.at23.altinn.cloud",
    tt02: "https://am.ui.tt02.altinn.no",
    yt01: "https://am.ui.yt01.altinn.cloud",
};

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
    const base = accessManagementUrls[env];
    if (!base) {
        return null;
    }
    return {
        verge: `${base}/accessmanagement/ui/received-from/${encodeURIComponent(wardPartyUuid)}#guardianships`,
        ward: `${base}/accessmanagement/ui/poa-overview#guardianships`,
    };
}
