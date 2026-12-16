import { check } from "k6";

import { SystemUserChangeRequestFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { SystemUserChangeRequestClient } from "../../../../clients/access-management-bff/system-user-change-request/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets a system user change request.
 *
 * @param {SystemUserChangeRequestClient} systemUserChangeRequestClient Client
 * for the system user change request endpoints.
 * @param {string} changeRequestId Change request UUID.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {SystemUserChangeRequestFE|null} The change request.
 */
export function GetChangeRequest(
    systemUserChangeRequestClient,
    changeRequestId,
    labels = null,
) {
    const res = withRetries(
        () => systemUserChangeRequestClient.GetChangeRequest(
            changeRequestId,
            labels,
        ),
        "GetChangeRequest",
    );

    /** @type {SystemUserChangeRequestFE|null} */
    let changeRequest = null;

    const succeed = check(res, {
        "GetChangeRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return changeRequest;
    }

    check(res, {
        "GetChangeRequest - body is valid": (r) => {
            try {
                changeRequest = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return changeRequest;
}
