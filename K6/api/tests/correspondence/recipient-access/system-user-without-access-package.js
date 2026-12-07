import { group } from "k6";

import { DialogSearchParamsBuilder } from "../../../../clients/dialogporten/enduser/dialogs-search-params-builder.js";
import { getItemFromList } from "../../../../helpers.js";
import { DownloadAttachmentRefused } from "../../../building-blocks/correspondence/correspondence/index.js";
import { GetDialogRefused, GetDialogs } from "../../../building-blocks/dialogporten/enduser/index.js";
import { CorrespondenceDialogDomainChecks } from "../../../domain-checks/correspondence/dialog.js";
import { arrangeCorrespondenceToSystemUser, cleanupCorrespondenceToSystemUser, getRefusalOptions, getSystemUserClients } from "./common.js";

/**
 * @typedef {import("./common.js").CorrespondenceToSystemUser} CorrespondenceToSystemUser
 */

/**
 * An access package the customers hold and can grant a system user, but which
 * the correspondence resource does not grant read on.
 */
const OTHER_ACCESS_PACKAGE = "urn:altinn:accesspackage:jordbruk";

const searchLabel = { step: "Search for the dialog" };
const dialogLabel = { step: "Get the dialog" };
const downloadLabel = { step: "Download the attachment" };

export const options = getRefusalOptions([searchLabel, dialogLabel, downloadLabel]);

/**
 * Gives an organisation a system user with an access package the
 * correspondence resource does not grant read on, and sends the organisation a
 * correspondence with an attachment.
 *
 * @returns {CorrespondenceToSystemUser[]} What the test and the teardown work on.
 */
export function setup() {
    return arrangeCorrespondenceToSystemUser({
        systemNamePrefix: "k6-correspondence-systemuser-without-package-",
        grantedAccessPackage: OTHER_ACCESS_PACKAGE,
    });
}

/**
 * Test: a system user without the access package cannot read a correspondence
 * sent to its organisation.
 *
 * The setup has seen the dialog as the sender, so the system user not finding
 * it says it is kept out, not that the dialog is missing.
 *
 * @param {CorrespondenceToSystemUser[]} arranged What the setup arranged.
 */
export default function (arranged) {
    const { systemUser, correspondenceId, attachmentId, dialogId, sendersReference } = getItemFromList(arranged);
    const { dialogportenClient, correspondenceClient } = getSystemUserClients(systemUser);

    group("The system user does not find the correspondence in Dialogporten", function () {
        const searchParams = new DialogSearchParamsBuilder()
            .withParties([systemUser.customer.orgNo])
            .withExternalReference(sendersReference)
            .build();

        const dialogs = GetDialogs(dialogportenClient, searchParams, searchLabel);

        CorrespondenceDialogDomainChecks.CheckDialogNotListed(dialogs, dialogId);
    });

    group("The system user cannot open the dialog", function () {
        GetDialogRefused(dialogportenClient, 403, dialogId, dialogLabel);
    });

    group("The system user cannot download the attachment", function () {
        DownloadAttachmentRefused(correspondenceClient, 401, correspondenceId, attachmentId, downloadLabel);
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
