import { group } from "k6";

import { getItemFromList } from "../../../../helpers.js";
import { DownloadAttachment, DownloadAttachmentRefused } from "../../../building-blocks/correspondence/correspondence/index.js";
import { GetDialog, GetDialogRefused } from "../../../building-blocks/dialogporten/enduser/index.js";
import { CorrespondenceDialogDomainChecks } from "../../../domain-checks/correspondence/dialog.js";
import { getCorrespondenceTestConfiguration } from "../commons.js";
import { arrangeCorrespondenceToPerson, attachmentDownloadUrl, getPersonClients, getRefusalOptions } from "./common.js";

/**
 * @typedef {import("./common.js").CorrespondenceToPerson} CorrespondenceToPerson
 */

/**
 * The level bruno-correspondence requires for persons.
 */
const REQUIRED_AUTH_LEVEL = 4;

/**
 * One below it, the level a system user gets in with.
 */
const LOWER_AUTH_LEVEL = 3;

const allowedDialogLabel = { step: "Get the dialog at level 4" };
const allowedDownloadLabel = { step: "Download the attachment at level 4" };
const refusedDialogLabel = { step: "Get the dialog at level 3" };
const refusedDownloadLabel = { step: "Download the attachment at level 3" };

export const options = getRefusalOptions([allowedDialogLabel, allowedDownloadLabel, refusedDialogLabel, refusedDownloadLabel]);

/**
 * Sends an organisation a correspondence with an attachment.
 *
 * @returns {CorrespondenceToPerson[]} What the test works on.
 */
export function setup() {
    return arrangeCorrespondenceToPerson();
}

/**
 * Test: a person logged in at level 3 cannot read a correspondence that
 * requires level 4.
 *
 * The person is daglig leder or innehaver, so they hold the access package the
 * resource grants read on. The same person first reads the correspondence at
 * level 4, so the refusal at level 3 can only be down to the authentication
 * level, not to the row or the token missing something the PDP needs.
 *
 * @param {CorrespondenceToPerson[]} arranged What the setup arranged.
 */
export default function (arranged) {
    const { customer, correspondenceId, attachmentId, dialogId, sendersReference } = getItemFromList(arranged);
    const configuration = getCorrespondenceTestConfiguration();

    const readAtRequiredLevel = group("At level 4 the person opens the dialog and downloads the attachment", function () {
        const { dialogportenClient, correspondenceClient } = getPersonClients(customer, REQUIRED_AUTH_LEVEL);

        const dialog = GetDialog(dialogportenClient, dialogId, allowedDialogLabel);

        const dialogIsRight = CorrespondenceDialogDomainChecks.CheckDialogForCorrespondence(dialog, {
            dialogId,
            resourceId: configuration.resourceId,
            recipientOrgNo: customer.orgNo,
            sendersReference,
        });
        const linkIsRight = CorrespondenceDialogDomainChecks.CheckAttachmentLinksToCorrespondence(
            dialog,
            attachmentDownloadUrl(correspondenceId, attachmentId),
        );

        const downloaded = DownloadAttachment(correspondenceClient, correspondenceId, attachmentId, allowedDownloadLabel);

        return CorrespondenceDialogDomainChecks.CheckDownloadedAttachment(downloaded, configuration.attachmentSizeBytes) &&
            dialogIsRight &&
            linkIsRight;
    });

    // Without the control a refusal below says nothing about the level.
    if (!readAtRequiredLevel) {
        return;
    }

    const { dialogportenClient, correspondenceClient } = getPersonClients(customer, LOWER_AUTH_LEVEL);

    group("At level 3 the person cannot open the dialog", function () {
        GetDialogRefused(dialogportenClient, 403, dialogId, refusedDialogLabel);
    });

    group("At level 3 the person cannot download the attachment", function () {
        DownloadAttachmentRefused(correspondenceClient, 401, correspondenceId, attachmentId, refusedDownloadLabel);
    });
}
