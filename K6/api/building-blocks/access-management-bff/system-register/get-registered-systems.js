import { check } from "k6";

import { RegisteredSystemFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemRegisterClient } from "../../../../clients/access-management-bff/system-register/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the systems in the system register.
 *
 * @param {SystemRegisterClient} systemRegisterClient Client for the system
 * register endpoints.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<RegisteredSystemFE>|null} The registered systems.
 */
export function GetRegisteredSystems(systemRegisterClient, labels = null) {
    const res = withRetries(
        () => systemRegisterClient.GetRegisteredSystems(labels),
        "GetRegisteredSystems",
    );

    /** @type {Array<RegisteredSystemFE>|null} */
    let systems = null;

    const succeed = check(res, {
        "GetRegisteredSystems - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return systems;
    }

    check(res, {
        "GetRegisteredSystems - body is valid": (r) => {
            try {
                systems = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return systems;
}
