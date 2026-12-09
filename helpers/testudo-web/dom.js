// Small helpers for making elements. Text is written with textContent, never
// as HTML.

import { icon } from "./icons.js";

/**
 * Makes an element with classes and text.
 *
 * @param {string} tag The tag, e.g. div.
 * @param {string} className The classes.
 * @param {string} [text] The text.
 * @returns {HTMLElement} The element.
 */
export function element(tag, className, text) {
    const e = document.createElement(tag);
    if (className) {
        e.className = className;
    }
    if (text !== undefined) {
        e.textContent = text;
    }
    return e;
}

/**
 * Makes a value with a button that copies it, e.g. a fødselsnummer. The
 * button shows a check for a moment when it has copied, and does not open
 * the row it is in.
 *
 * @param {string} value The value.
 * @param {string} label What the value is, for screen readers.
 * @param {string} [className] More classes for the value.
 * @returns {HTMLElement} The value and the button.
 */
export function copyable(value, label, className = "") {
    const box = element("span", `copyable ${className}`.trim());
    const button = Object.assign(document.createElement("button"), { type: "button", className: "copy-button", title: "Kopier" });
    button.setAttribute("aria-label", `Kopier ${label}`);
    button.append(icon("copy"));
    button.addEventListener("click", async (event) => {
        event.stopPropagation();
        try {
            await navigator.clipboard.writeText(value);
            button.replaceChildren(icon("check"));
            button.classList.add("copied");
            button.title = "Kopiert";
        } catch {
            button.title = "Kunne ikke kopiere";
        }
        setTimeout(() => {
            button.replaceChildren(icon("copy"));
            button.classList.remove("copied");
            button.title = "Kopier";
        }, 1500);
    });
    box.append(element("span", "", value), button);
    return box;
}
