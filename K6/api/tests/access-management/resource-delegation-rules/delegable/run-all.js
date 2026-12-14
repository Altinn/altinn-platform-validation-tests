import { readRequestTestUsers, REQUEST_FIXTURES, setup as sharedSetup } from "../commons.js";
import runDelegationCheckDelegable from "./delegation-check-delegable.js";
import runDelegationCheckNotDelegable from "./delegation-check-not-delegable.js";
import runEnduserRequestDelegable from "./enduser-request-delegable.js";
import runEnduserRequestNotDelegable from "./enduser-request-not-delegable.js";
import runServiceOwnerConnectionsNotDelegable from "./service-owner-connections-not-delegable.js";
import runServiceOwnerRequestDelegable from "./service-owner-request-delegable.js";
import runServiceOwnerRequestNotDelegable from "./service-owner-request-not-delegable.js";

/**
 * The shared daglig ledere, and the own ones of the tests that create a
 * request.
 *
 * @returns {{users: Array<import("../commons.js").DailyManagerRow>, enduserRequestUsers: Array<import("../commons.js").DailyManagerRow>, serviceOwnerRequestUsers: Array<import("../commons.js").DailyManagerRow>}} The test data.
 */
export function setup() {
    return {
        ...sharedSetup(),
        enduserRequestUsers: readRequestTestUsers(REQUEST_FIXTURES.ENDUSER),
        serviceOwnerRequestUsers: readRequestTestUsers(REQUEST_FIXTURES.SERVICE_OWNER),
    };
}

/**
 * Runs the tests in this folder once, in one k6 run.
 *
 * The v2 request tests are left out, since v2 is not live in every environment
 * this folder runs in; functional.yaml schedules them where it is.
 *
 * @param {ReturnType<typeof setup>} data The test data read in setup.
 * @returns {void}
 */
export default function (data) {
    runDelegationCheckNotDelegable(data);
    runDelegationCheckDelegable(data);
    runServiceOwnerConnectionsNotDelegable(data);
    runEnduserRequestNotDelegable(data);
    runEnduserRequestDelegable({ users: data.enduserRequestUsers });
    runServiceOwnerRequestNotDelegable(data);
    runServiceOwnerRequestDelegable({ users: data.serviceOwnerRequestUsers });
}
