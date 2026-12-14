import { check } from "k6";

import { CorrespondenceClient } from "../../../../clients/correspondence/index.js";
import { withRetries } from "../../common/retry.js";

/**
 * Downloads an attachment belonging to a correspondence, expecting
 * Correspondence to refuse the reader.
 *
 * {@link DownloadAttachment} asserts 200 and hands back the attachment, so the
 * scenarios that mean to be refused come here instead.
 *
 * @param {CorrespondenceClient} correspondenceClient Client for the Correspondence API.
 * @param {number} expectedStatus The status the request is expected to be refused with.
 * @param {string} correspondenceId Correspondence identifier.
 * @param {string} attachmentId Attachment identifier.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {boolean} True if the request was refused with the expected status.
 */
export function DownloadAttachmentRefused(
    correspondenceClient,
    expectedStatus,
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
            "DownloadAttachmentRefused",
        ))
    );

    const refused = check(res, {
        "DownloadAttachmentRefused - status code is as expected": (r) =>
            r.status === expectedStatus,
    });

    if (!refused) {
        console.log(`expected status ${expectedStatus}, got ${res.status}`);
        console.log(res.body);
    }

    return refused;
}
