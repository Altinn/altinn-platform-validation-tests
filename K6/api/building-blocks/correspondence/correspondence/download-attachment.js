import { check } from "k6";

import { CorrespondenceClient } from "../../../../clients/correspondence/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Downloads an attachment belonging to a correspondence.
 *
 * @param {CorrespondenceClient} correspondenceClient
 * Client for the Correspondence API.
 * @param {string} correspondenceId
 * Correspondence identifier.
 * @param {string} attachmentId
 * Attachment identifier.
 * @param {{[key: string]: string}|null} [labels]
 * Optional k6 request labels.
 * @returns {import("k6/http").RefinedResponse<"binary">|null}
 * Response containing the binary attachment, or null if the request failed.
 */
export function DownloadAttachment(
    correspondenceClient,
    correspondenceId,
    attachmentId,
    labels = null,
) {
    // The download answers with bytes rather than text, which the retry helper,
    // written for the json endpoints, has no way to express.
    const res = /** @type {import("k6/http").RefinedResponse<"binary">} */ (
        /** @type {unknown} */ (withRetries(
            () => /** @type {import("k6/http").RefinedResponse<"text">} */ (
                /** @type {unknown} */ (correspondenceClient.DownloadAttachment(
                    correspondenceId,
                    attachmentId,
                    labels,
                ))
            ),
            "DownloadAttachment",
        ))
    );

    const succeed = check(res, {
        "DownloadAttachment - status code is 200": (r) =>
            r.status === 200,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);

        return null;
    }

    return res;
}
