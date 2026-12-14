import { fail, group } from "k6";

import { CorrespondenceClient } from "../../../../clients/correspondence/index.js";
import { DialogSearchParams, DialogSearchParamsBuilder } from "../../../../clients/dialogporten/enduser/dialogs-search-params-builder.js";
import { EnduserApiClient } from "../../../../clients/dialogporten/enduser/index.js";
import { PersonalTokenBuilder, PersonalTokenGenerator, SystemUserTokenBuilder, SystemUserTokenGenerator } from "../../../../common-imports.js";
import { fetchTestData, getItemFromList, getOptions, lazy, requireEnv, retry } from "../../../../helpers.js";
import { AltinnScopes, CreateScopeString, DigDirScopes } from "../../../../scopes.js";
import { GetCorrespondence, UploadCorrespondences } from "../../../building-blocks/correspondence/correspondence/index.js";
import { GetDialogs } from "../../../building-blocks/dialogporten/enduser/index.js";
import { AttachmentDomainChecks } from "../../../domain-checks/correspondence/attachment.js";
import { CorrespondenceDomainChecks } from "../../../domain-checks/correspondence/correspondence.js";
import { arrangeApprovedSystemUser, cleanupArranged, pickVendor } from "../../authentication/change-request-system-user/commons.js";
import { buildUploadCorrespondenceForm, getCorrespondenceTestConfiguration, getEnterpriseSenderClient } from "../commons.js";

/**
 * @typedef {import("../../authentication/change-request-system-user/commons.js").ArrangedSystemUser} ArrangedSystemUser
 * @typedef {import("../../authentication/commons.js").EndUser} EndUser
 */

/**
 * The access package the correspondence resource grants read on.
 *
 * bruno-correspondence permits this package to read, with level 4 for persons
 * and level 3 for system users. The customers in the end user fixture are daglig
 * leder or innehaver, who hold it without anyone having delegated it to them, so
 * they can grant it to the system user.
 */
export const ACCESS_PACKAGE = "urn:altinn:accesspackage:ordinaer-post-til-virksomheten";

/**
 * What a reader's token needs: Dialogporten to find the dialog, Correspondence
 * to follow its link.
 */
const READER_SCOPES = CreateScopeString([
    DigDirScopes.DIALOGPORTEN.DEFAULT,
    AltinnScopes.CORRESPONDENCE.READ,
]);

/**
 * Whether to draw a random customer. RANDOMIZE=false picks a fixed one, so a run
 * can be reproduced, the same way the system user arrange does.
 */
const randomize = (__ENV.RANDOMIZE ?? "true") === "true";

const sendLabel = { step: "Arrange - send the correspondence" };
const publishedLabel = { step: "Arrange - wait for the correspondence to be published" };

/**
 * A correspondence sent to an organisation, and what a test needs to find it
 * again.
 *
 * @typedef {object} SentCorrespondence
 * @property {string} correspondenceId The correspondence that was sent.
 * @property {string} attachmentId The attachment that was uploaded with it.
 * @property {string} dialogId The dialog Correspondence created for it, as the sender sees it.
 * @property {string} sendersReference The sender's reference, which the dialog carries as its external reference.
 */

/**
 * A correspondence sent to an organisation that has a system user.
 *
 * @typedef {SentCorrespondence & {systemUser: ArrangedSystemUser}} CorrespondenceToSystemUser
 */

/**
 * A correspondence sent to an organisation, and the person who reads it.
 *
 * @typedef {SentCorrespondence & {customer: EndUser}} CorrespondenceToPerson
 */

/**
 * What a test arranges.
 *
 * @typedef {object} ArrangeCorrespondenceParams
 * @property {string} systemNamePrefix Prefix for the generated system name. No other test's prefix may start with it, since the cleanup sweeps on it with startsWith.
 * @property {string} grantedAccessPackage Urn of the access package the system user is granted.
 */

/**
 * Gives a customer a system user with an access package, and sends the
 * customer a correspondence with an attachment.
 *
 * Call from a test's setup. The system user is registered by a vendor and
 * approved by the customer through the same flow the authentication tests use.
 * A send that breaks, by failing or by throwing, removes the system user again
 * before it stops the run, since k6 skips the teardown when the setup gives up
 * and the sweep cannot remove a system that still has an approved system user.
 *
 * The correspondence is not removed afterwards, like in the other correspondence
 * tests.
 *
 * @param {ArrangeCorrespondenceParams} params What the calling test needs arranged.
 * @returns {CorrespondenceToSystemUser[]} A single arranged correspondence, as a list so the test picks from it with getItemFromList.
 */
export function arrangeCorrespondenceToSystemUser({ systemNamePrefix, grantedAccessPackage }) {
    // Throws when the configuration is missing, so it goes before anything is
    // created rather than inside the send.
    getCorrespondenceTestConfiguration();

    const [systemUser] = arrangeApprovedSystemUser({
        systemNamePrefix,
        vendorOrgNo: pickVendor(),
        grantedRights: [],
        grantedAccessPackages: [grantedAccessPackage],
    });

    /** @type {SentCorrespondence|null} */
    let sent;

    try {
        sent = sendCorrespondence(systemUser.customer.orgNo);
    } catch (err) {
        // The token generator throws on anything but 200, and withRetries does
        // not catch it.
        cleanupArranged([systemUser]);

        throw err;
    }

    if (sent === null) {
        cleanupArranged([systemUser]);

        fail("cannot continue: the correspondence was not published with a dialog");
    }

    return [{ ...sent, systemUser }];
}

/**
 * Sends a customer from the end user fixture a correspondence with an
 * attachment, for the daglig leder or innehaver to read as a person.
 *
 * Call from a test's setup. The correspondence is not removed afterwards, like
 * in the other correspondence tests.
 *
 * @returns {CorrespondenceToPerson[]} A single arranged correspondence, as a list so the test picks from it with getItemFromList.
 */
export function arrangeCorrespondenceToPerson() {
    requireEnv(["ENVIRONMENT", "BASE_URL"]);

    /** @type {EndUser} */
    const customer = getItemFromList(fetchTestData(`authentication/change-request-system-user/end-users-${__ENV.ENVIRONMENT}.csv`), randomize);

    // Logged so a failing run can be traced back to its row.
    console.log(`arrangeCorrespondenceToPerson - drew customer ${customer.orgNo}`);

    const sent = sendCorrespondence(customer.orgNo);

    if (sent === null) {
        fail("cannot continue: the correspondence was not published with a dialog");
    }

    return [{ ...sent, customer }];
}

/**
 * Sends an organisation a correspondence with an attachment, and waits for it
 * to be published with a dialog.
 *
 * @param {string} orgNo Organisation number of the recipient.
 * @returns {SentCorrespondence|null} The sent correspondence, or null when it was not sent or not published with a dialog.
 */
function sendCorrespondence(orgNo) {
    // Correspondence takes an organisation as an urn or with its country code,
    // not as a bare organisation number.
    const recipient = `urn:altinn:organization:identifier-no:${orgNo}`;
    const form = buildUploadCorrespondenceForm(recipient);

    const sent = group("Arrange - the service owner sends the organisation a correspondence", function () {
        return UploadCorrespondences(getEnterpriseSenderClient(), form, sendLabel);
    });

    const wasSent = CorrespondenceDomainChecks.CheckInitializedCorrespondences(sent, [recipient]) &&
        AttachmentDomainChecks.CheckAttachmentIds(sent, 1);
    const correspondenceId = sent?.correspondences?.[0]?.correspondenceId;
    const attachmentId = sent?.attachmentIds?.[0];

    if (!wasSent || correspondenceId === undefined || attachmentId === undefined) {
        return null;
    }

    // The dialog turns up before the correspondence is published, and until it is
    // Correspondence answers the recipient with 404.
    const dialogId = waitForPublishedDialog(correspondenceId);

    if (dialogId === null) {
        return null;
    }

    return {
        correspondenceId,
        attachmentId,
        dialogId,
        sendersReference: String(form["Correspondence.SendersReference"]),
    };
}

/**
 * Waits for a correspondence to be published with a dialog, as the sender sees it.
 *
 * The sender's view is what says the dialog exists, so a test where the reader
 * should not see it cannot pass only because it was not created yet.
 *
 * @param {string} correspondenceId The correspondence that was sent.
 * @returns {string|null} Identifier of the dialog, or null when the correspondence was not published with one within the retries.
 */
function waitForPublishedDialog(correspondenceId) {
    const senderClient = getEnterpriseSenderClient();

    /** @type {string|null} */
    let dialogId = null;

    group("Arrange - the correspondence is published with a dialog", function () {
        retry(() => {
            const overview = GetCorrespondence(senderClient, correspondenceId, publishedLabel);

            dialogId = overview?.status === "Published" ? CorrespondenceDomainChecks.FindDialogId(overview) : null;

            return dialogId !== null;
        }, { retries: 12, intervalSeconds: 5, testscenario: "waitForPublishedDialog" });
    });

    return dialogId;
}

/**
 * Builds options for a test where the reader is meant to be refused.
 *
 * Every check has to pass, like in the other correspondence tests, but the
 * refusals are failed requests to k6, so http_req_failed is not held to zero.
 *
 * @param {{ [key: string]: string }[]} labels Request labels.
 * @returns Options for a refusal test.
 */
export function getRefusalOptions(labels) {
    const options = getOptions(labels);

    options.thresholds.checks = ["rate>=1.0"];

    return options;
}

/**
 * Removes the system users the setup arranged.
 *
 * @param {CorrespondenceToSystemUser[]} arranged What arrangeCorrespondenceToSystemUser returned.
 */
export function cleanupCorrespondenceToSystemUser(arranged) {
    cleanupArranged((arranged ?? []).map((item) => item.systemUser));
}

/**
 * Creates and caches the clients the system user reads with.
 *
 * @returns {{tokenGenerator: SystemUserTokenGenerator, dialogportenClient: EnduserApiClient, correspondenceClient: CorrespondenceClient}} The token generator and the clients behind it.
 */
const getCachedSystemUserClients = lazy(function () {
    const tokenGenerator = new SystemUserTokenGenerator();

    return {
        tokenGenerator,
        dialogportenClient: new EnduserApiClient(__ENV.BASE_URL, tokenGenerator),
        correspondenceClient: new CorrespondenceClient(__ENV.BASE_URL, tokenGenerator),
    };
});

/**
 * Returns the clients authenticated as a system user.
 *
 * The token names the vendor and the client id the system was registered with,
 * the way a token from the Maskinporten exchange does.
 *
 * @param {ArrangedSystemUser} systemUser The system user to act as.
 * @returns {{dialogportenClient: EnduserApiClient, correspondenceClient: CorrespondenceClient}} Clients acting as the system user.
 */
export function getSystemUserClients(systemUser) {
    const { tokenGenerator, dialogportenClient, correspondenceClient } = getCachedSystemUserClients();

    tokenGenerator.setTokenGeneratorOptions(
        new SystemUserTokenBuilder()
            .withEnvironment(__ENV.ENVIRONMENT)
            .withSystemUserId(systemUser.systemUserId)
            .withSystemUserOrganizationNumber(systemUser.customer.orgNo)
            .withConsumerOrganizationNumber(systemUser.vendorOrgNo)
            .withClientId(systemUser.clientId)
            .withScopes(READER_SCOPES)
            .build(),
    );

    return { dialogportenClient, correspondenceClient };
}

/**
 * Creates and caches the clients a person reads with.
 *
 * @returns {{tokenGenerator: PersonalTokenGenerator, dialogportenClient: EnduserApiClient, correspondenceClient: CorrespondenceClient}} The token generator and the clients behind it.
 */
const getCachedPersonClients = lazy(function () {
    const tokenGenerator = new PersonalTokenGenerator();

    return {
        tokenGenerator,
        dialogportenClient: new EnduserApiClient(__ENV.BASE_URL, tokenGenerator),
        correspondenceClient: new CorrespondenceClient(__ENV.BASE_URL, tokenGenerator),
    };
});

/**
 * Returns the clients authenticated as the person in a customer.
 *
 * @param {EndUser} customer The customer whose daglig leder or innehaver reads.
 * @param {number} authLevel The authentication level the person logged in with.
 * @returns {{dialogportenClient: EnduserApiClient, correspondenceClient: CorrespondenceClient}} Clients acting as the person.
 */
export function getPersonClients(customer, authLevel) {
    const { tokenGenerator, dialogportenClient, correspondenceClient } = getCachedPersonClients();

    tokenGenerator.setTokenGeneratorOptions(
        new PersonalTokenBuilder()
            .withEnvironment(__ENV.ENVIRONMENT)
            .withPid(customer.userPid)
            .withUserId(customer.userId)
            .withPartyUuid(customer.userPartyUuid)
            .withAuthLevel(authLevel)
            .withScopes(READER_SCOPES)
            .build(),
    );

    return { dialogportenClient, correspondenceClient };
}

/**
 * Builds the search for the dialog Correspondence created for a correspondence.
 *
 * @param {string} recipientOrgNo Organisation number of the recipient.
 * @param {string} sendersReference The sender's reference the dialog carries.
 * @returns {DialogSearchParams} The search parameters.
 */
export function dialogSearchFor(recipientOrgNo, sendersReference) {
    return new DialogSearchParamsBuilder()
        .withParties([recipientOrgNo])
        .withExternalReference(sendersReference)
        .build();
}

/**
 * Finds the dialog Correspondence created for a correspondence, as the reader
 * sees it.
 *
 * Searches once. The setup has already waited until the sender sees the
 * correspondence published with a dialog, and in every run so far the reader's
 * search found it on the first try, so a search that comes back empty is a
 * finding rather than a lag to wait out.
 *
 * @param {EnduserApiClient} dialogportenClient Client acting as the reader.
 * @param {string} recipientOrgNo Organisation number of the recipient.
 * @param {string} sendersReference The sender's reference the dialog carries.
 * @param {{[key: string]: string}} label Request label.
 * @returns {string|undefined} Identifier of the dialog, or undefined when the search did not list it.
 */
export function findDialog(dialogportenClient, recipientOrgNo, sendersReference, label) {
    return GetDialogs(dialogportenClient, dialogSearchFor(recipientOrgNo, sendersReference), label)?.items?.[0]?.id;
}

/**
 * The url Correspondence downloads an attachment from, which the dialog's link
 * for the attachment should be.
 *
 * @param {string} correspondenceId The correspondence the attachment belongs to.
 * @param {string} attachmentId The attachment that was uploaded with it.
 * @returns {string} The download url.
 */
export function attachmentDownloadUrl(correspondenceId, attachmentId) {
    return `${__ENV.BASE_URL}/correspondence/api/v1/correspondence/${correspondenceId}/attachment/${attachmentId}/download`;
}
