import { check } from "k6";

import { SettingsClient } from "../../../../clients/access-management-bff/settings/index.js";
import { NotificationAddressResponse } from "../../../../clients/profil/organizations/organizations.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Gets the notification addresses of an organisation.
 *
 * @param {SettingsClient} settingsClient Client for the settings endpoints.
 * @param {string} orgNumber Organisation number.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Array<NotificationAddressResponse>|null} The notification
 * addresses. An empty array if there are none (204).
 */
export function GetNotificationAddresses(
    settingsClient,
    orgNumber,
    labels = null,
) {
    const res = withRetries(
        () => settingsClient.GetNotificationAddresses(orgNumber, labels),
        "GetNotificationAddresses",
    );

    /** @type {Array<NotificationAddressResponse>|null} */
    let notificationAddresses = null;

    const succeed = check(res, {
        "GetNotificationAddresses - status code is 200 or 204": (r) =>
            r.status === 200 || r.status === 204,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return notificationAddresses;
    }

    if (res.status === 204) {
        return [];
    }

    check(res, {
        "GetNotificationAddresses - body is valid": (r) => {
            try {
                notificationAddresses = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return notificationAddresses;
}
