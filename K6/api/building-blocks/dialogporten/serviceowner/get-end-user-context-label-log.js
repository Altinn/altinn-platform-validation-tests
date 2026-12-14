import { check } from "k6";

import { ServiceOwnerApiClient } from "../../../../clients/dialogporten/serviceowner/index.js";
import { V1ServiceOwnerEndUserContextQueriesSearchLabelAssignmentLog_LabelAssignmentLog } from "../../../../clients/dialogporten/serviceowner/types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the label assignment log of a dialog: when each end user label was set or
 * removed, and by whom.
 *
 * GET /dialogs/{dialogId}/endusercontext/labellog
 *
 * @param {ServiceOwnerApiClient} serviceOwnerApiClient - client to interact with the API
 * @param {string} dialogId - id of the dialog
 * @param {string|null} [enduserId] - the end user to act on behalf of; the end user must have access to the dialog
 * @param {{[x: string]: string}|null} [labels] - Object containing request labels as key/value pairs.
 * @returns {V1ServiceOwnerEndUserContextQueriesSearchLabelAssignmentLog_LabelAssignmentLog[]} Parsed response body, or an empty array when the call failed.
 */
export function GetEndUserContextLabelLog(
    serviceOwnerApiClient,
    dialogId,
    enduserId = null,
    labels = null,
) {
    const res = withRetries(
        () => serviceOwnerApiClient.GetEndUserContextLabelLog(
            dialogId,
            enduserId,
            labels,
        ),
        "GetEndUserContextLabelLog",
    );

    /** @type {V1ServiceOwnerEndUserContextQueriesSearchLabelAssignmentLog_LabelAssignmentLog[]} */
    let labelAssignmentLog = [];

    const success = check(res, {
        "GetEndUserContextLabelLog - status code MUST be 200": (res) => res.status == 200,
    });

    if (!success) {
        console.log(res.status);
        console.log(res.body);

        return labelAssignmentLog;
    }

    check(res, {
        "GetEndUserContextLabelLog - body is valid": (r) => {
            try {
                labelAssignmentLog = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return labelAssignmentLog;
}
