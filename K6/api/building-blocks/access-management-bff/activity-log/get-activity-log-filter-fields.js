import { check } from "k6";

import { ActivityLogClient } from "../../../../clients/access-management-bff/activity-log/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the fields the activity log of an area can be filtered on.
 *
 * @param {ActivityLogClient} activityLogClient Client for the activity log
 * endpoints.
 * @param {string} area The area to get the filter fields for.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<string>|null} The filter fields of the area.
 */
export function GetActivityLogFilterFields(
    activityLogClient,
    area,
    labels = null,
) {
    const res = withRetries(
        () => activityLogClient.GetActivityLogFilterFields(area, labels),
        "GetActivityLogFilterFields",
    );

    /** @type {Array<string>|null} */
    let filterFields = null;

    const succeed = check(res, {
        "GetActivityLogFilterFields - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return filterFields;
    }

    check(res, {
        "GetActivityLogFilterFields - body is valid": (r) => {
            try {
                filterFields = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return filterFields;
}
