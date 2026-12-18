// A run-all.js whose checks all pass, for the tests of testudo k6 run-all.
import { check, group } from "k6";

import runSecond from "./second.js";

export const options = {
    thresholds: { checks: ["rate==1"] },
};

export function setup() {
    return { value: 1 };
}

export default function (data) {
    group("As a user, I can do the first thing", () => {
        check(data.value, { "the value is 1": (v) => v === 1 });
    });
    runSecond();
}
