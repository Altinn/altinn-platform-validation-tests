import { check } from "k6";

import { Altinn2ForgotPasswordRequest, Altinn2ForgotPasswordResponse } from "../../../../clients/access-management-bff/common/common.types.js";
import { SelfIdentifiedUserClient } from "../../../../clients/access-management-bff/self-identified-user/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Starts password recovery for a self identified Altinn 2 account.
 *
 * @param {SelfIdentifiedUserClient} selfIdentifiedUserClient Client for the
 * self identified user endpoints.
 * @param {Altinn2ForgotPasswordRequest|null} [body] The account to recover the
 * password for. Use {@link Altinn2ForgotPasswordRequestBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {Altinn2ForgotPasswordResponse|null} Where the password recovery was
 * sent.
 */
export function SendForgotPassword(
    selfIdentifiedUserClient,
    body = null,
    labels = null,
) {
    const res = withRetries(
        () => selfIdentifiedUserClient.SendForgotPassword(body, labels),
        "SendForgotPassword",
    );

    /** @type {Altinn2ForgotPasswordResponse|null} */
    let response = null;

    const succeed = check(res, {
        "SendForgotPassword - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return response;
    }

    check(res, {
        "SendForgotPassword - body is valid": (r) => {
            try {
                response = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return response;
}
