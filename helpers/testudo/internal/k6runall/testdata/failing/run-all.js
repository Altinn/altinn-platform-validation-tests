// A run-all.js with a failed check, a crossed threshold and an error that
// stops the iteration, for the tests of testudo k6 run-all.
import { check, group } from "k6";

export const options = {
    thresholds: { checks: ["rate==1"] },
};

export default async function () {
    check(1, { "the first check passes": (v) => v === 1 });
    group("A group", () => {
        check(1, { "the second check fails": (v) => v === 2 });
    });
    throw new Error("the third test failed");
}

export function teardown() {
    console.log("teardown ran");
}
