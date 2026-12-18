import { check } from "k6";

export default function () {
    check(2, { "the second value is 2": (v) => v === 2 });
}
