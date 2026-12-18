// Written by testudo k6 run-all, which runs this script instead of the
// run-all.js it imports. It runs the run-all.js as it is: its options, setup,
// default function and teardown. It also counts the errors that stop setup, an
// iteration or teardown, and prints the summary testudo reads in place of the
// k6 end-of-test summary. testudo writes it again on each run.
import { Counter } from "k6/metrics";

import * as suite from {{.Import}};

export * from {{.Import}};

const setupErrors = new Counter("testudo_setup_errors");
const iterationErrors = new Counter("testudo_iteration_errors");
const teardownErrors = new Counter("testudo_teardown_errors");

// The metrics the summary has the values of.
const summaryMetrics = [
    "iterations",
    "http_reqs",
    "http_req_failed",
    "testudo_setup_errors",
    "testudo_iteration_errors",
    "testudo_teardown_errors",
];

export async function setup() {
    if (typeof suite.setup !== "function") {
        return undefined;
    }
    try {
        return await suite.setup();
    } catch (e) {
        setupErrors.add(1);
        throw e;
    }
}

export default async function (data) {
    if (typeof suite.default !== "function") {
        return;
    }
    try {
        await suite.default(data);
    } catch (e) {
        iterationErrors.add(1);
        throw e;
    }
}

export async function teardown(data) {
    if (typeof suite.teardown !== "function") {
        return;
    }
    try {
        await suite.teardown(data);
    } catch (e) {
        teardownErrors.add(1);
        throw e;
    }
}

function collectChecks(group, groups, checks) {
    for (const check of group.checks || []) {
        checks.push({ groups, name: check.name, passes: check.passes, fails: check.fails });
    }
    for (const g of group.groups || []) {
        collectChecks(g, groups.concat(g.name), checks);
    }
}

// The summary is one line of JSON on stdout, after the marker testudo looks
// for. It leaves out the setup data, which can hold tokens and test users.
export function handleSummary(data) {
    const checks = [];
    collectChecks(data.root_group, [], checks);
    const thresholds = [];
    for (const [metric, m] of Object.entries(data.metrics)) {
        for (const [threshold, result] of Object.entries(m.thresholds || {})) {
            thresholds.push({ metric, threshold, ok: result.ok });
        }
    }
    const metrics = {};
    for (const name of summaryMetrics) {
        if (data.metrics[name]) {
            metrics[name] = data.metrics[name].values;
        }
    }
    const summary = {
        duration_ms: data.state.testRunDurationMs,
        checks,
        thresholds,
        metrics,
    };
    return { stdout: "\n" + {{.MarkerJS}} + JSON.stringify(summary) + "\n" };
}
