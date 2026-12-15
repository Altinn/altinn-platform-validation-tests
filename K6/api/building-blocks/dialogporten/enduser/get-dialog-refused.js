import { check } from "k6";

import { EnduserApiClient } from "../../../../clients/dialogporten/enduser/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets a dialog by id, expecting Dialogporten to refuse the reader.
 *
 * {@link GetDialog} asserts 200 and hands back the dialog, so the scenarios that
 * mean to be refused come here instead.
 *
 * @param {EnduserApiClient} enduserApiClient Client for the Dialogporten end user API.
 * @param {number} expectedStatus The status the request is expected to be refused with.
 * @param {string} dialogId Identifier of the dialog.
 * @param {{[x: string]: string}|null} [labels] Object containing request labels as key/value pairs.
 * @returns {boolean} True if the request was refused with the expected status.
 */
export function GetDialogRefused(enduserApiClient, expectedStatus, dialogId, labels = null) {
    const res = withRetries(
        () => enduserApiClient.GetDialog(dialogId, labels),
        "GetDialogRefused",
    );

    const refused = check(res, {
        "GetDialogRefused - status code is as expected": (r) => r.status === expectedStatus,
    });

    if (!refused) {
        console.log(`expected status ${expectedStatus}, got ${res.status}`);
        console.log(res.body);
    }

    return refused;
}
