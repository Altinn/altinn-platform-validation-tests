import http from "k6/http";

import { buildUrl, requestParams } from "../common/request.js";
import { FindOrganizationsQuery, FindPersonsQuery, FindRolesQuery } from "./testudo.types.js";

const TAGS = {
    FindPersons: {
        action: "testudo-find-persons",
    },
    FindOrganizations: {
        action: "testudo-find-organizations",
    },
    FindRoles: {
        action: "testudo-find-roles",
    },
};

/**
 * testudo serve in the k6 cluster (infra/k8s/testudo). It is only reachable
 * inside the cluster.
 */
const TESTUDO_CLUSTER_URL = "http://testudo.testudo.svc.cluster.local";

/**
 * Client for the Find endpoints of testudo serve: test persons and
 * organizations that exist both in Tenor and in Register, as the find commands
 * of testudo give them.
 *
 * Swagger: helpers/detect-new-swagger-versions/.swagger/testudo.json, made
 * from the code of testudo serve, which also serves it at GET /openapi.json.
 * The types in testudo.types.js are made from it.
 *
 * The tests use testudo serve in the k6 cluster, the default base URL. The
 * container app behind the testudo web page is for people, not for the tests.
 * On your own machine, run `testudo serve` and give http://localhost:8080.
 *
 * testudo serve takes no token: it is only reachable inside the cluster, and
 * calls Tenor and Register with keys of its own. Each query parameter is a
 * flag of the find command, with the same name and values. The response is
 * CSV unless the query asks for `format: "json"` (or `json: true`) or
 * `format: "text"`.
 *
 * @example
 * const testudo = new TestudoClient();
 * const response = testudo.FindPersons({ env: "at23", count: 5, format: "json" });
 * const persons = /** @type {Array<Person>} *\/ (response.json());
 */
class TestudoClient {
    /**
     * @param {string} [baseUrl] Base URL: testudo serve in the k6 cluster,
     * unless given, e.g. http://localhost:8080.
     */
    constructor(baseUrl = TESTUDO_CLUSTER_URL) {
        /**
         * Base API path.
         */
        this.BASE_PATH = "/find";

        /**
         * Fully-qualified API path.
         */
        this.FULL_PATH = `${baseUrl}${this.BASE_PATH}`;
    }

    static get TAGS() {
        return TAGS;
    }

    /**
     * Finds test persons: persons in Folkeregisteret in Tenor who exist in
     * Register in the environment, or with `verge` the verges with roles from
     * the same person. Same as testudo find persons.
     *
     * @param {FindPersonsQuery|null} [query] Query parameters.
     * @param {{[key: string]: string}|null} [labels] Optional k6 request tags.
     * @returns {http.RefinedResponse<"text">} The persons, as CSV unless the
     * query asks for another format; as JSON an `Array<Person>`.
     */
    FindPersons(query = null, labels = null) {
        const endpoint = `${this.FULL_PATH}/persons`;
        return http.get(
            buildUrl(endpoint, query),
            requestParams({
                endpoint,
                action: TAGS.FindPersons.action,
                labels,
                token: null,
                // The format is in the query, so no Accept header.
                accept: null,
            }),
        );
    }

    /**
     * Finds test organizations: organizations in Enhetsregisteret in Tenor
     * that exist in Register in the environment, with the leader or the
     * person with the roles in `role`, or with `rolleinnehaver` the enhet the
     * role is registered in. Same as testudo find organizations.
     *
     * @param {FindOrganizationsQuery|null} [query] Query parameters.
     * @param {{[key: string]: string}|null} [labels] Optional k6 request tags.
     * @returns {http.RefinedResponse<"text">} The organizations, as CSV unless
     * the query asks for another format; as JSON an `Array<Organization>`.
     */
    FindOrganizations(query = null, labels = null) {
        const endpoint = `${this.FULL_PATH}/organizations`;
        return http.get(
            buildUrl(endpoint, query),
            requestParams({
                endpoint,
                action: TAGS.FindOrganizations.action,
                labels,
                token: null,
                // The format is in the query, so no Accept header.
                accept: null,
            }),
        );
    }

    /**
     * Finds the roles in Enhetsregisteret of the organizations, with the
     * holder of each role in Register. Same as testudo find roles.
     *
     * @param {FindRolesQuery|null} [query] Query parameters.
     * @param {{[key: string]: string}|null} [labels] Optional k6 request tags.
     * @returns {http.RefinedResponse<"text">} The roles, as CSV with one row
     * per role unless the query asks for another format; as JSON an
     * `Array<Organization>` with the roles in `rollegrupper`.
     */
    FindRoles(query = null, labels = null) {
        const endpoint = `${this.FULL_PATH}/roles`;
        return http.get(
            buildUrl(endpoint, query),
            requestParams({
                endpoint,
                action: TAGS.FindRoles.action,
                labels,
                token: null,
                // The format is in the query, so no Accept header.
                accept: null,
            }),
        );
    }
}

export { TestudoClient };
