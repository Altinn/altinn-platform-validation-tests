// A run-all.js with a failed check and a crossed threshold, which exports the
// handleSummary in K6/summary.js, for the test that reads what it prints.
import { check, group } from "k6";

export { handleSummary } from "../../../../../../K6/summary.js";

export const options = {
    thresholds: { checks: ["rate==1"] },
};

export default function () {
    check(1, { "the first check passes": (v) => v === 1 });
    group("A group", () => {
        check(1, { "the second check fails": (v) => v === 2 });
    });
}
