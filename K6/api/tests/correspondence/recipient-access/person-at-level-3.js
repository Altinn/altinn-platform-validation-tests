import { group } from "k6";

import { getItemFromList } from "../../../../helpers.js";
import { DownloadAttachmentRefused } from "../../../building-blocks/correspondence/correspondence/index.js";
import { GetDialogRefused } from "../../../building-blocks/dialogporten/enduser/index.js";
import { arrangeCorrespondenceToPerson, getPersonClients, getRefusalOptions } from "./common.js";

/**
 * @typedef {import("./common.js").CorrespondenceToPerson} CorrespondenceToPerson
 */

/**
 * One below the level bruno-correspondence requires for persons.
 */
const AUTH_LEVEL = 3;

const dialogLabel = { step: "Get the dialog" };
const downloadLabel = { step: "Download the attachment" };

export const options = getRefusalOptions([dialogLabel, downloadLabel]);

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
 * resource grants read on. What keeps them out is the authentication level, the
 * same level a system user gets in with.
 *
 * @param {CorrespondenceToPerson[]} arranged What the setup arranged.
 */
export default function (arranged) {
    const { customer, correspondenceId, attachmentId, dialogId } = getItemFromList(arranged);
    const { dialogportenClient, correspondenceClient } = getPersonClients(customer, AUTH_LEVEL);

    group("The person cannot open the dialog", function () {
        GetDialogRefused(dialogportenClient, 403, dialogId, dialogLabel);
    });

    group("The person cannot download the attachment", function () {
        DownloadAttachmentRefused(correspondenceClient, 401, correspondenceId, attachmentId, downloadLabel);
    });
}
