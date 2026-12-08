import runAltinnApps, { setup as setupAltinnApps } from "./altinn-apps/run-all.js";
import runConsent, { setup as setupConsent } from "./consent/run-all.js";
import runActivityLog, { setup as setupActivityLog } from "./enduser/activity-log/run-all.js";
import runEnduserAuthorizedParties, { setup as setupEnduserAuthorizedParties } from "./enduser/authorized-parties/run-all.js";
import runClientDelegations, { setup as setupClientDelegations } from "./enduser/client-delegations/run-all.js";
import runClientDelegationsV2, { setup as setupClientDelegationsV2, teardown as teardownClientDelegationsV2 } from "./enduser/client-delegations-v2/run-all.js";
import runConnections, { setup as setupConnections } from "./enduser/connections/run-all.js";
import runRequest, { setup as setupRequest } from "./enduser/request/run-all.js";
import runRoles, { setup as setupRoles } from "./metadata/roles/run-all.js";
import runResourceOwnerAuthorizedParties, { setup as setupResourceOwnerAuthorizedParties } from "./resource-owner/authorized-parties/run-all.js";
import runForUserManyParties, { setup as setupForUserManyParties } from "./resource-owner/get-authorized-parties/for-user-many-parties/run-all.js";
import runGetAuthorizedParties, { setup as setupGetAuthorizedParties } from "./resource-owner/get-authorized-parties/run-all.js";
import runMaskinportenSchema, { setup as setupMaskinportenSchema } from "./resource-owner/maskinporten-schema/run-all.js";
import runServiceOwnerConnections, { setup as setupServiceOwnerConnections, teardown as teardownServiceOwnerConnections } from "./service-owner/connections/run-all.js";

/**
 * Runs a folder's setup where its fixtures exist, and warns and returns null elsewhere
 * so the folder is skipped instead of stopping the whole run.
 *
 * @template T
 * @param {string} folder The folder, for the warning.
 * @param {string[]} environments Where the folder has fixtures.
 * @param {() => T} setupFolder The folder's setup.
 * @returns {T | null} The setup result, or null where the folder is skipped.
 */
function setupWhereSeeded(folder, environments, setupFolder) {
    if (environments.includes(__ENV.ENVIRONMENT)) {
        return setupFolder();
    }

    console.warn(`setup - skipping ${folder} in ${__ENV.ENVIRONMENT}: its fixtures only exist for ${environments.join(", ")}`);

    return null;
}

/**
 * k6 setup stage. Runs every folder's setup, keeping the results apart so each
 * folder still gets exactly the data it declared.
 *
 * @returns One entry per folder, null for a folder skipped in this environment.
 */
export function setup() {
    return {
        altinnApps: setupWhereSeeded("altinn-apps", ["tt02"], setupAltinnApps),
        consent: setupConsent(),
        activityLog: setupActivityLog(),
        enduserAuthorizedParties: setupWhereSeeded("enduser/authorized-parties", ["at22", "tt02"], setupEnduserAuthorizedParties),
        clientDelegations: setupClientDelegations(),
        clientDelegationsV2: setupWhereSeeded("enduser/client-delegations-v2", ["at22", "at23", "tt02"], setupClientDelegationsV2),
        connections: setupConnections(),
        request: setupRequest(),
        roles: setupRoles(),
        resourceOwnerAuthorizedParties: setupWhereSeeded("resource-owner/authorized-parties", ["at22"], setupResourceOwnerAuthorizedParties),
        getAuthorizedParties: setupGetAuthorizedParties(),
        forUserManyParties: setupForUserManyParties(),
        maskinportenSchema: setupMaskinportenSchema(),
        serviceOwnerConnections: setupWhereSeeded("service-owner/connections", ["at22", "at23", "tt02"], setupServiceOwnerConnections),
    };
}

/**
 * Runs every access management test in the repo once, in one k6 run.
 *
 * The folders each have a run-all.js of their own, which is the one to reach for
 * while working in a single folder. This is the one to reach for after touching
 * something they share.
 *
 * tls-valid is left out, since it needs the k6/x/tls extension and plain k6 would
 * refuse the whole run over it. The consent lookup test only has data in yt01, and
 * the many-parties tests only have users in yt01, tt02 and at23, so they run last.
 * Folders without fixtures for the environment are skipped, see setupWhereSeeded.
 *
 * @param {ReturnType<typeof setup>} data Setup results, keyed per folder.
 */
export default function (data) {
    runRoles();
    if (data.altinnApps !== null) {
        runAltinnApps();
    }
    runActivityLog(data.activityLog);
    if (data.enduserAuthorizedParties) {
        runEnduserAuthorizedParties(data.enduserAuthorizedParties);
    }
    runClientDelegations();
    if (data.clientDelegationsV2) {
        runClientDelegationsV2(data.clientDelegationsV2);
    }
    runConnections(data.connections);
    runRequest(data.request);
    if (data.resourceOwnerAuthorizedParties) {
        runResourceOwnerAuthorizedParties(data.resourceOwnerAuthorizedParties);
    }
    runGetAuthorizedParties(data.getAuthorizedParties);
    runMaskinportenSchema(data.maskinportenSchema);
    if (data.serviceOwnerConnections) {
        runServiceOwnerConnections(data.serviceOwnerConnections);
    }
    runConsent(data.consent);
    runForUserManyParties();
}

/**
 * k6 teardown stage. Removes what the folders arranged.
 *
 * @param {ReturnType<typeof setup>} data Setup results, keyed per folder.
 */
export function teardown(data) {
    if (data.clientDelegationsV2) {
        teardownClientDelegationsV2(data.clientDelegationsV2);
    }
    if (data.serviceOwnerConnections) {
        teardownServiceOwnerConnections(data.serviceOwnerConnections);
    }
}
