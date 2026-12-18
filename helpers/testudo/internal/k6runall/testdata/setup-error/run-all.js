// A run-all.js whose setup fails, for the tests of testudo k6 run-all.
import { check } from "k6";

export function setup() {
    throw new Error("setup failed");
}

export default function () {
    check(1, { "never runs": (v) => v === 1 });
}
