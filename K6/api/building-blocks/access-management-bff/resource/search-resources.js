import { check } from "k6";

import { PaginatedListOfServiceResourceFE } from "../../../../clients/access-management-bff/common/common.types.js";
import { ResourceClient } from "../../../../clients/access-management-bff/resource/index.js";
import { SearchResourcesQuery } from "../../../../clients/access-management-bff/resource/resource.types.js";
import { withRetries } from "../../common/retry.js";

/**
 * Searches the resources a party can delegate.
 *
 * @param {ResourceClient} resourceClient Client for the resource endpoints.
 * @param {SearchResourcesQuery|null} [queryParams] Optional query parameters.
 * Use {@link SearchResourcesQueryBuilder}.
 * @param {{[key: string]: string}|null} [labels] Optional k6 request labels.
 * @returns {PaginatedListOfServiceResourceFE|null} Paginated list of matching
 * resources. An empty page if nothing matched (204).
 */
export function SearchResources(
    resourceClient,
    queryParams = null,
    labels = null,
) {
    const res = withRetries(
        () => resourceClient.SearchResources(queryParams, labels),
        "SearchResources",
    );

    /** @type {PaginatedListOfServiceResourceFE|null} */
    let resources = null;

    const succeed = check(res, {
        "SearchResources - status code is 200 or 204": (r) =>
            r.status === 200 || r.status === 204,
    });

    if (!succeed) {
        console.log(res.status);
        console.log(res.body);
        return resources;
    }

    if (res.status === 204) {
        return { page: queryParams?.Page ?? 0, numEntriesTotal: 0, pageList: [] };
    }

    check(res, {
        "SearchResources - body is valid": (r) => {
            try {
                resources = JSON.parse(r.body);

                return true;
            } catch (err) {
                console.log("Unable to parse response body");
                console.log(r.body);

                return false;
            }
        },
    });

    return resources;
}
