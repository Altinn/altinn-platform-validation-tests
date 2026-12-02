import { check } from "k6";

/**
 * @typedef {import("../../../clients/access-management/enduser/connections/connections.types.js").RightCheckDto} RightCheckDto
 * @typedef {import("../../../clients/access-management/enduser/connections/connections.types.js").ResourceCheckDto} ResourceCheckDto
 * @typedef {import("../../../clients/access-management/enduser/connections/connections.types.js").InstanceCheckDto} InstanceCheckDto
 * @typedef {ResourceCheckDto|InstanceCheckDto} DelegationCheckAnswer The answer of the resource or the instance delegation check.
 * @typedef {import("../../../clients/access-management/enduser/connections/connections.types.js").DelegationCheckReasonCode} ReasonCode
 */

/**
 * Checks for whether Access Management hands out a resource or refuses it.
 *
 * Written for Altinn/altinn-auth#4860, which moves the delegable flag and the
 * access list mode from a call to the resource registry to Access Management's
 * own copy of the resource. Nothing is meant to change for the caller, so these
 * pin down what both answers look like today and keep doing so after the move:
 * a copy that got the flag wrong in either direction shows up as one of them
 * failing.
 */

/**
 * Reason codes the delegation check puts on a right it refuses, as the
 * DelegationCheckReasonCode enum serializes them.
 */
export const DelegationCheckReasonCode = Object.freeze({
    ResourceNotDelegable: "ResourceNotDelegable",
    AccessListValidationFail: "AccessListValidationFail",
});

/**
 * Error codes Access Management answers a refused resource with.
 *
 * ResourceNotDelegable is Problems.ResourceNotDelegable (AM, 42), used by the
 * service owner connections endpoints. ResourceIsNotDelegable is
 * ValidationErrors.ResourceIsNotDelegable (AM, 49), used by both request APIs,
 * where it arrives as one of the validation errors on a 400.
 * FromPartyNotOnAccessList is Problems.FromPartyNotOnAccessList (AM, 53), which
 * the service owner delegation answers once Altinn/altinn-auth#4186 is fixed.
 */
export const ProblemCode = Object.freeze({
    ResourceNotDelegable: "AM-00042",
    ResourceIsNotDelegable: "AM.VLD-00049",
    FromPartyNotOnAccessList: "AM-00053",
});

/**
 * Checks that the delegation check refused every right on the resource, giving
 * the expected reason for each.
 *
 * The check answers 200 either way, so the refusal is in the body: each right
 * comes back with result false and the reason among its reason codes. An empty
 * list of rights would pass "every right" without saying anything, so at least
 * one right is required.
 *
 * @param {DelegationCheckAnswer|null} resourceCheck The delegation check response.
 * @param {ReasonCode} reasonCode The reason every right has to carry. See DelegationCheckReasonCode.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if every right was refused for that reason.
 */
function CheckDelegationCheckRefused(resourceCheck, reasonCode, operation) {
    /** @type {Array<RightCheckDto>} */
    const rights = resourceCheck?.rights ?? [];

    const success = check(rights, {
        "CheckDelegationCheckRefused - the resource has rights to check": (r) => r.length > 0,
        "CheckDelegationCheckRefused - no right is delegable": (r) =>
            r.every((right) => right?.result === false),
        "CheckDelegationCheckRefused - every right gives the expected reason": (r) =>
            r.every((right) => (right?.reasonCodes ?? []).includes(reasonCode)),
    });

    if (!success) {
        console.error(
            `CheckDelegationCheckRefused - ${operation} did not refuse every right with ${reasonCode}: ${JSON.stringify(rights)}`,
        );
    }

    return success;
}

/**
 * Collects every error code in a problem details body: the top-level one, and
 * the codes of the validation errors under it.
 *
 * @param {import("../../../clients/common/problem-details.types.js").AltinnProblemDetails|null} body The problem details.
 * @returns {Array<string>} The codes.
 */
function problemCodes(body) {
    // ASP.NET's own validation problems carry errors as an object keyed by
    // field rather than a list, so only lists are read.
    const asList = (/** @type {unknown} */ value) => (Array.isArray(value) ? value : []);
    const nested = [...asList(body?.validationErrors), ...asList(body?.errors)];

    return [body?.code, ...nested.map((error) => error?.code)]
        .filter((code) => typeof code === "string");
}

/**
 * Checks that a refusal carries the expected error code.
 *
 * The status code has already been checked by the building block, called with
 * the error status the test expects. What is left is which error the API gave:
 * the top-level code, or one of the codes of the validation errors under it.
 *
 * @param {import("../../../clients/common/problem-details.types.js").AltinnProblemDetails|null} problem The problem details the building block returned.
 * @param {string} code The expected error code. See ProblemCode.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if the refusal carries that code.
 */
function CheckProblemCode(problem, code, operation) {
    const success = check(problem, {
        "CheckProblemCode - the refusal carries the expected error code": (p) => problemCodes(p).includes(code),
    });

    if (!success) {
        console.error(`CheckProblemCode - ${operation} was expected to answer ${code}, answered ${JSON.stringify(problem)}`);
    }

    return success;
}

/**
 * Checks that the delegation check let every right on the resource through.
 *
 * The counterpart of CheckDelegationCheckRefused, for a delegable resource the
 * caller holds every right on. A local copy that wrongly marked the resource as
 * not delegable would show up here as rights refused for ResourceNotDelegable.
 *
 * @param {DelegationCheckAnswer|null} resourceCheck The delegation check response.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if every right is delegable.
 */
function CheckDelegationCheckGranted(resourceCheck, operation) {
    /** @type {Array<RightCheckDto>} */
    const rights = resourceCheck?.rights ?? [];

    const success = check(rights, {
        "CheckDelegationCheckGranted - the resource has rights to check": (r) => r.length > 0,
        "CheckDelegationCheckGranted - every right is delegable": (r) =>
            r.every((right) => right?.result === true),
        "CheckDelegationCheckGranted - no right is refused as not delegable": (r) =>
            r.every((right) => !(right?.reasonCodes ?? []).includes(DelegationCheckReasonCode.ResourceNotDelegable)),
    });

    if (!success) {
        console.error(`CheckDelegationCheckGranted - ${operation} did not let every right through: ${JSON.stringify(rights)}`);
    }

    return success;
}

/**
 * Checks that a resource request was created with the expected status.
 *
 * The building blocks have checked the status code and that the body parsed.
 * What is left is whether it is a request at all, and in the state the API
 * promises: Pending for an enduser request, Draft for a service owner one.
 *
 * @param {{id?: string, status?: string}|null} request The created request.
 * @param {string} status The status the request should have.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if the request was created as expected.
 */
function CheckRequestCreated(request, status, operation) {
    const success = check(request, {
        "CheckRequestCreated - a request is returned": (r) => Boolean(r?.id),
        "CheckRequestCreated - the request has the expected status": (r) => r?.status === status,
    });

    if (!success) {
        console.error(`CheckRequestCreated - ${operation} was expected to return a ${status} request, returned: ${JSON.stringify(request)}`);
    }

    return success;
}

/**
 * Checks that the delegation check gave the reason to no right at all.
 *
 * For a case where a rule must not apply, such as an access list for a person:
 * the rights may well be refused for other reasons, but not for this one.
 *
 * @param {DelegationCheckAnswer|null} resourceCheck The delegation check response.
 * @param {ReasonCode} reasonCode The reason no right may carry. See DelegationCheckReasonCode.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if the check answered and no right carries the reason.
 */
function CheckNoRightRefusedFor(resourceCheck, reasonCode, operation) {
    const success = check(resourceCheck, {
        "CheckNoRightRefusedFor - the check answered": (r) => Array.isArray(r?.rights),
        "CheckNoRightRefusedFor - no right is refused for the reason": (r) =>
            (r?.rights ?? []).every((right) => !(right?.reasonCodes ?? []).includes(reasonCode)),
    });

    if (!success) {
        console.error(`CheckNoRightRefusedFor - ${operation} refused a right for ${reasonCode}: ${JSON.stringify(resourceCheck?.rights)}`);
    }

    return success;
}

/**
 * Checks that the delegation check allowed exactly the given actions, and
 * refused every other one for the given reason.
 *
 * For an access list limited to some actions: the actions on the list are let
 * through, the rest are refused because of the list.
 *
 * @param {DelegationCheckAnswer|null} resourceCheck The delegation check response.
 * @param {Array<string>} allowedActions The actions that have to be delegable, e.g. ["read"].
 * @param {ReasonCode} reasonCode The reason every other action has to be refused for.
 * @param {string} operation Name of the operation, used in the logs.
 * @returns {boolean} True if the rights split as expected.
 */
function CheckDelegationCheckActions(resourceCheck, allowedActions, reasonCode, operation) {
    /** @type {Array<RightCheckDto>} */
    const rights = resourceCheck?.rights ?? [];
    const isAllowed = (/** @type {RightCheckDto} */ right) => allowedActions.includes(right?.right?.action?.value ?? "");

    const success = check(rights, {
        "CheckDelegationCheckActions - every listed action is delegable": (r) =>
            allowedActions.every((action) => r.some((right) => right?.right?.action?.value === action && right?.result === true)),
        "CheckDelegationCheckActions - every other action is refused for the reason": (r) =>
            r.filter((right) => !isAllowed(right)).length > 0
            && r.filter((right) => !isAllowed(right)).every((right) => right?.result === false && (right?.reasonCodes ?? []).includes(reasonCode)),
    });

    if (!success) {
        console.error(`CheckDelegationCheckActions - ${operation} did not allow only ${allowedActions.join(",")}: ${JSON.stringify(rights)}`);
    }

    return success;
}

/**
 * Checks that the delegation check followed a change to the delegable flag in
 * the Resource Registry before the time ran out.
 *
 * @param {number|null} seconds How long it took, or null when the time ran out.
 * @param {boolean} delegable The flag the resource was changed to.
 * @param {number} timeoutSeconds How long it was given.
 * @returns {boolean} True if it followed in time.
 */
function CheckPropagatedInTime(seconds, delegable, timeoutSeconds) {
    const success = check(seconds, {
        "CheckPropagatedInTime - the delegation check reflects the change in time": (s) => s !== null,
    });

    if (!success) {
        console.error(`CheckPropagatedInTime - the delegation check did not reflect delegable=${delegable} within ${timeoutSeconds} s`);
    }

    return success;
}

export const ResourceDelegationDomainChecks = {
    CheckDelegationCheckActions,
    CheckDelegationCheckGranted,
    CheckDelegationCheckRefused,
    CheckNoRightRefusedFor,
    CheckProblemCode,
    CheckPropagatedInTime,
    CheckRequestCreated,
};
