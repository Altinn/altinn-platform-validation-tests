import { check } from "k6";

import { PaginatedListOfV1EndUserDialogsQueriesSearch_Dialog, V1EndUserDialogsQueriesGet_Dialog } from "../../../clients/dialogporten/enduser/types.js";

/**
 * What the dialog Correspondence created for a correspondence should say.
 *
 * @typedef {object} ExpectedCorrespondenceDialog
 * @property {string} dialogId The dialog the sender sees on the correspondence.
 * @property {string} resourceId The correspondence resource the correspondence was sent on.
 * @property {string} recipientOrgNo Organisation number of the recipient.
 * @property {string} sendersReference The sender's reference, which Correspondence carries over as the dialog's external reference.
 */

/**
 * Checks that a dialog is the one Correspondence created for a correspondence.
 *
 * @param {V1EndUserDialogsQueriesGet_Dialog|null} dialog The dialog as an end user reads it.
 * @param {ExpectedCorrespondenceDialog} expected What the correspondence was sent with.
 * @returns {boolean} True if the dialog belongs to the correspondence.
 */
function CheckDialogForCorrespondence(dialog, expected) {
    const success = check(dialog, {
        "CheckDialogForCorrespondence - Dialog is the one the sender sees": (d) =>
            d?.id === expected.dialogId,
        "CheckDialogForCorrespondence - Dialog is on the correspondence resource": (d) =>
            d?.serviceResource === `urn:altinn:resource:${expected.resourceId}`,
        "CheckDialogForCorrespondence - Dialog belongs to the recipient": (d) =>
            d?.party === `urn:altinn:organization:identifier-no:${expected.recipientOrgNo}`,
        "CheckDialogForCorrespondence - Dialog carries the sender's reference": (d) =>
            d?.externalReference === expected.sendersReference,
    });

    if (!success) {
        console.error(
            `CheckDialogForCorrespondence - expected ${JSON.stringify(expected)}, got id ${dialog?.id}, serviceResource ${dialog?.serviceResource}, party ${dialog?.party}, externalReference ${dialog?.externalReference}`,
        );
    }

    return success;
}

/**
 * Finds the link the dialog gives for downloading an attachment.
 *
 * @param {V1EndUserDialogsQueriesGet_Dialog|null} dialog The dialog as an end user reads it.
 * @returns {string|undefined} The first attachment url, or undefined when the dialog has none.
 */
function FindAttachmentUrl(dialog) {
    return dialog?.attachments?.[0]?.urls?.[0]?.url;
}

/**
 * Checks that the reader may open the dialog's attachment, and that its link
 * points at the attachment in Correspondence.
 *
 * Dialogporten replaces the url with "urn:dialogporten:unauthorized" when the
 * reader may not open it, so the link only says where it goes when the
 * attachment is authorized.
 *
 * @param {V1EndUserDialogsQueriesGet_Dialog|null} dialog The dialog as an end user reads it.
 * @param {string} correspondenceId The correspondence the attachment belongs to.
 * @param {string} attachmentId The attachment that was uploaded with it.
 * @returns {boolean} True if the attachment is authorized and links to Correspondence.
 */
function CheckAttachmentLinksToCorrespondence(dialog, correspondenceId, attachmentId) {
    const expectedPath = `/correspondence/api/v1/correspondence/${correspondenceId}/attachment/${attachmentId}/download`;
    const url = FindAttachmentUrl(dialog);

    const success = check(dialog, {
        "CheckAttachmentLinksToCorrespondence - Dialog has one attachment": (d) =>
            d?.attachments?.length === 1,
        "CheckAttachmentLinksToCorrespondence - Reader may open the attachment": (d) =>
            d?.attachments?.[0]?.isAuthorized === true,
        "CheckAttachmentLinksToCorrespondence - Link points at the attachment in Correspondence": () =>
            typeof url === "string" && url.endsWith(expectedPath),
    });

    if (!success) {
        console.error(
            `CheckAttachmentLinksToCorrespondence - expected a link ending in ${expectedPath}, got ${JSON.stringify(dialog?.attachments)}`,
        );
    }

    return success;
}

/**
 * Checks that a downloaded attachment is the one that was uploaded.
 *
 * @param {import("k6/http").RefinedResponse<"text">|null} response The download response.
 * @param {number} expectedSizeBytes Size of the uploaded attachment.
 * @returns {boolean} True if the downloaded attachment has the uploaded size.
 */
function CheckDownloadedAttachment(response, expectedSizeBytes) {
    const success = check(response, {
        "CheckDownloadedAttachment - Attachment has the uploaded size": (r) =>
            typeof r?.body === "string" && r.body.length === expectedSizeBytes,
    });

    if (!success) {
        console.error(
            `CheckDownloadedAttachment - expected ${expectedSizeBytes} bytes, got ${typeof response?.body === "string" ? response.body.length : "no body"}`,
        );
    }

    return success;
}

/**
 * Checks that a dialog search did not list the dialog for a correspondence.
 *
 * @param {PaginatedListOfV1EndUserDialogsQueriesSearch_Dialog|null} dialogs The search result.
 * @param {string} dialogId The dialog the sender sees on the correspondence.
 * @returns {boolean} True if the search answered and the dialog was not in it.
 */
function CheckDialogNotListed(dialogs, dialogId) {
    const success = check(dialogs, {
        "CheckDialogNotListed - Search answered": (d) => Array.isArray(d?.items),
        "CheckDialogNotListed - Dialog is not listed": (d) =>
            !(d?.items ?? []).some((item) => item.id === dialogId),
    });

    if (!success) {
        console.error(
            `CheckDialogNotListed - expected ${dialogId} to be left out, got ${JSON.stringify((dialogs?.items ?? []).map((item) => item.id))}`,
        );
    }

    return success;
}

export const CorrespondenceDialogDomainChecks = {
    CheckDialogNotListed,
    CheckDialogForCorrespondence,
    CheckAttachmentLinksToCorrespondence,
    CheckDownloadedAttachment,
};
