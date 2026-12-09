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
 * Makes a small button with only an icon, as Designsystemet draws it.
 *
 * @param {string} name The icon, from icons.js.
 * @param {string} label What the button does, for screen readers.
 * @returns {HTMLButtonElement} The button.
 */
export function iconButton(name, label) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ds-button";
    Object.assign(button.dataset, { variant: "tertiary", size: "sm", icon: "" });
    button.setAttribute("aria-label", label);
    button.append(icon(name));
    return button;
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
    const button = iconButton("copy", `Kopier ${label}`);
    button.title = "Kopier";
    button.addEventListener("click", async (event) => {
        event.stopPropagation();
        try {
            await navigator.clipboard.writeText(value);
            button.replaceChildren(icon("check"));
            button.title = "Kopiert";
        } catch {
            button.title = "Kunne ikke kopiere";
        }
        setTimeout(() => {
            button.replaceChildren(icon("copy"));
            button.title = "Kopier";
        }, 1500);
    });
    box.append(element("span", "", value), button);
    return box;
}
