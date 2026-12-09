// Small helpers for making elements. Text is written with textContent, never
// as HTML.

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
 * Makes a small button that looks like a link.
 *
 * @param {string} text The text on the button.
 * @param {string} label What the button does, for screen readers.
 * @returns {HTMLButtonElement} The button.
 */
export function linkButton(text, label) {
    const button = element("button", "btn btn-sm btn-link link-button", text);
    button.type = "button";
    button.setAttribute("aria-label", label);
    return button;
}

/**
 * Makes a value with a button that copies it, e.g. a fødselsnummer. The
 * button says Kopiert for a moment when it has copied, and does not open
 * the row it is in.
 *
 * @param {string} value The value.
 * @param {string} label What the value is, for screen readers.
 * @param {string} [className] More classes for the value.
 * @returns {HTMLElement} The value and the button.
 */
export function copyable(value, label, className = "") {
    const box = element("span", `copyable ${className}`.trim());
    const button = linkButton("Kopier", `Kopier ${label}`);
    button.addEventListener("click", async (event) => {
        event.stopPropagation();
        try {
            await navigator.clipboard.writeText(value);
            button.textContent = "Kopiert";
        } catch {
            button.textContent = "Kunne ikke kopiere";
        }
        setTimeout(() => button.textContent = "Kopier", 1500);
    });
    box.append(element("span", "", value), button);
    return box;
}
