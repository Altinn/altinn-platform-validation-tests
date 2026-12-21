/**
 * End-of-test summary for the run-all.js files. Every run-all.js exports this
 * handleSummary.
 *
 * It prints the usual k6 summary, and after it one line with the checks, the
 * thresholds and the HTTP requests as JSON, which testudo k6 run-all reads to
 * sum up a run of several folders. The setup data is left out of that line, since
 * it can hold tokens and test users.
 *
 * Docs: https://grafana.com/docs/k6/latest/results-output/end-of-test/custom-summary/
 */

import { textSummary } from "https://jslib.k6.io/k6-summary/0.1.0/index.js";

/**
 * Comes before the JSON on the line testudo k6 run-all reads. testudo looks for
 * the same text, so change both together.
 */
const RUN_ALL_SUMMARY_MARKER = "testudo-run-all-summary: ";

/**
 * The metrics whose values are in the line.
 */
const SUMMARY_METRICS = ["iterations", "http_reqs", "http_req_failed"];

/**
 * @typedef {object} SummaryCheck
 * @property {string} name Name of the check.
 * @property {number} passes Number of passing observations.
 * @property {number} fails Number of failing observations.
 */

/**
 * @typedef {object} SummaryGroup
 * @property {string} [name] Name of the group, absent on the root group.
 * @property {SummaryCheck[]} [checks] Checks registered directly in the group.
 * @property {SummaryGroup[]} [groups] Nested groups.
 */

/**
 * @typedef {object} SummaryMetric
 * @property {Record<string, number>} [values] Values of the metric, such as count, rate, passes and fails.
 * @property {Record<string, { ok: boolean }>} [thresholds] The thresholds on the metric, and whether they held.
 */

/**
 * @typedef {object} SummaryData
 * @property {SummaryGroup} root_group Root of the group tree.
 * @property {Record<string, SummaryMetric>} metrics Built-in and custom metrics.
 * @property {{ testRunDurationMs?: number, isStdOutTTY?: boolean }} [state] State of the test run.
 */

/**
 * A check, with the groups it is in, outermost first.
 *
 * @typedef {object} RunAllCheck
 * @property {string[]} groups Names of the groups the check is in.
 * @property {string} name Name of the check.
 * @property {number} passes Number of passing observations.
 * @property {number} fails Number of failing observations.
 */

/**
 * Flatten the group tree into one entry per check.
 *
 * @param {SummaryGroup} group Group from the k6 summary data, possibly nested.
 * @param {string[]} groups Names of the groups above it.
 * @param {RunAllCheck[]} checks Accumulator the checks are pushed onto.
 * @returns {RunAllCheck[]} The accumulator, for convenience.
 */
function collectChecks(group, groups, checks) {
    for (const check of group.checks ?? []) {
        checks.push({ groups, name: check.name, passes: check.passes, fails: check.fails });
    }

    for (const g of group.groups ?? []) {
        collectChecks(g, [...groups, g.name ?? ""], checks);
    }

    return checks;
}

/**
 * The line testudo k6 run-all reads.
 *
 * @param {SummaryData} data End-of-test summary data from k6.
 * @returns {string} The marker and the summary as JSON.
 */
function runAllSummaryLine(data) {
    /** @type {{ metric: string, threshold: string, ok: boolean }[]} */
    const thresholds = [];
    for (const [metric, m] of Object.entries(data.metrics)) {
        for (const [threshold, result] of Object.entries(m.thresholds ?? {})) {
            thresholds.push({ metric, threshold, ok: result.ok });
        }
    }

    /** @type {Record<string, Record<string, number>>} */
    const metrics = {};
    for (const name of SUMMARY_METRICS) {
        const values = data.metrics[name]?.values;
        if (values) {
            metrics[name] = values;
        }
    }

    const summary = {
        duration_ms: data.state?.testRunDurationMs ?? 0,
        checks: collectChecks(data.root_group, [], []),
        thresholds,
        metrics,
    };

    return RUN_ALL_SUMMARY_MARKER + JSON.stringify(summary);
}

/**
 * @param {SummaryData} data End-of-test summary data from k6.
 * @returns {{ stdout: string }} Output written by k6 when the test ends.
 */
export function handleSummary(data) {
    const text = textSummary(data, { indent: " ", enableColors: Boolean(data.state?.isStdOutTTY) });

    return {
        stdout: `${text}\n\n${runAllSummaryLine(data)}\n`,
    };
}
