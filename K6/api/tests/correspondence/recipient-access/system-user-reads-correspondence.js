import { group } from "k6";

import { getItemFromList } from "../../../../helpers.js";
import { DownloadAttachment } from "../../../building-blocks/correspondence/correspondence/index.js";
import { GetDialog } from "../../../building-blocks/dialogporten/enduser/index.js";
import { CorrespondenceDialogDomainChecks } from "../../../domain-checks/correspondence/dialog.js";
import { getCorrespondenceOptions, getCorrespondenceTestConfiguration } from "../commons.js";
import { ACCESS_PACKAGE, arrangeCorrespondenceToSystemUser, attachmentDownloadUrl, cleanupCorrespondenceToSystemUser, findDialog, getSystemUserClients } from "./common.js";

/**
 * @typedef {import("./common.js").CorrespondenceToSystemUser} CorrespondenceToSystemUser
 */

const searchLabel = { step: "Find the dialog" };
const dialogLabel = { step: "Get the dialog" };
const downloadLabel = { step: "Download the attachment" };

export const options = getCorrespondenceOptions([searchLabel, dialogLabel, downloadLabel]);

/**
 * Gives an organisation a system user with the access package the
 * correspondence resource requires, and sends the organisation a correspondence
 * with an attachment.
 *
 * @returns {CorrespondenceToSystemUser[]} What the test and the teardown work on.
 */
export function setup() {
    return arrangeCorrespondenceToSystemUser({
        systemNamePrefix: "k6-correspondence-systemuser-reads-",
        grantedAccessPackage: ACCESS_PACKAGE,
    });
}

/**
 * Test: a system user reads a correspondence sent to its organisation.
 *
 * The system user finds the correspondence in Dialogporten. The dialog's link
 * for the attachment has to be the attachment's download url in Correspondence,
 * and the system user downloads the attachment from there. It gets in
 * through the access package its organisation granted it, with the
 * authentication level 3 every system user token has, while persons need level
 * 4 on the same resource.
 *
 * @param {CorrespondenceToSystemUser[]} arranged What the setup arranged.
 */
export default function (arranged) {
    const { systemUser, correspondenceId, attachmentId, dialogId, sendersReference } = getItemFromList(arranged);
    const configuration = getCorrespondenceTestConfiguration();
    const recipientOrgNo = systemUser.customer.orgNo;
    const { dialogportenClient, correspondenceClient } = getSystemUserClients(systemUser);

    const dialog = group("The system user finds the correspondence in Dialogporten", function () {
        const foundId = findDialog(dialogportenClient, recipientOrgNo, sendersReference, searchLabel);

        if (foundId === undefined) {
            return null;
        }

        const found = GetDialog(dialogportenClient, foundId, dialogLabel);

        CorrespondenceDialogDomainChecks.CheckDialogForCorrespondence(found, {
            dialogId,
            resourceId: configuration.resourceId,
            recipientOrgNo,
            sendersReference,
        });

        return found;
    });

    if (!CorrespondenceDialogDomainChecks.CheckAttachmentLinksToCorrespondence(dialog, attachmentDownloadUrl(correspondenceId, attachmentId))) {
        return;
    }

    group("The system user downloads the attachment the dialog links to", function () {
        const downloaded = DownloadAttachment(correspondenceClient, correspondenceId, attachmentId, downloadLabel);

        CorrespondenceDialogDomainChecks.CheckDownloadedAttachment(downloaded, configuration.attachmentSizeBytes);
    });
}

/**
 * k6 teardown stage. Removes the system user and the system the setup arranged.
 *
 * @param {CorrespondenceToSystemUser[]} arranged What the setup arranged.
 */
export function teardown(arranged) {
    cleanupCorrespondenceToSystemUser(arranged);
}
