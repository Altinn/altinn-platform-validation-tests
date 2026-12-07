import { check } from "k6";

import { RequestV2Client } from "../../../../../clients/access-management/enduser/request-v2/index.js";
import { RequestDto, RequestedRightKeysDto } from "../../../../../clients/access-management/enduser/request-v2/request-v2.types.js";
import { withRetries } from "../../../common/retry.js";

/**
 * Changes the rights a pending sent resource request asks for.
 *
 * @param {RequestV2Client} requestClient Client for the v2 enduser Request API.
 * @param {string} party Party UUID of the sender.
 * @param {string} id Request UUID.
 * @param {RequestedRightKeysDto} body
 * The right keys to ask for instead. At least one is required.
 * @param {{[key: string]: string}|null} [labels]
 * Optional k6 request labels.
 * @returns {RequestDto|null} Updated request.
 */
export function UpdateSentResourceRequest(
    requestClient,
    party,
    id,
    body,
    labels = null,
) {
    const res = withRetries(
        () => requestClient.UpdateSentResourceRequest(
            party,
            id,
            body,
            labels,
        ),
        "UpdateSentResourceRequest",
    );

    /** @type {RequestDto|null} */
    let request = null;

    const succeed = check(res, {
        "UpdateSentResourceRequest - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return request;
    }

    check(res, {
        "UpdateSentResourceRequest - body is valid": (r) => {
            try {
                request = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return request;
}
