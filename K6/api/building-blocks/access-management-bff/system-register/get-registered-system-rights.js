import { check } from "k6";

import { RegisteredSystemRightsFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemRegisterClient } from "../../../../clients/access-management-bff/system-register/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the rights a registered system asks for.
 *
 * @param {SystemRegisterClient} systemRegisterClient Client for the system
 * register endpoints.
 * @param {string} systemId System identifier.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {RegisteredSystemRightsFE|null} The rights of the system.
 */
export function GetRegisteredSystemRights(
    systemRegisterClient,
    systemId,
    labels = null,
) {
    const res = withRetries(
        () => systemRegisterClient.GetRegisteredSystemRights(
            systemId,
            labels,
        ),
        "GetRegisteredSystemRights",
    );

    /** @type {RegisteredSystemRightsFE|null} */
    let rights = null;

    const succeed = check(res, {
        "GetRegisteredSystemRights - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return rights;
    }

    check(res, {
        "GetRegisteredSystemRights - body is valid": (r) => {
            try {
                rights = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return rights;
}
