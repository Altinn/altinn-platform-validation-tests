// Small helpers for making elements. Text is written with textContent, never
// as HTML.

/**
 * Makes a small button that looks like a link.
 *
 * @param {string} text The text on the button.
 * @param {string} label What the button does, for screen readers.
 * @returns {HTMLButtonElement} The button.
 */
export function linkButton(text, label) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "btn btn-sm btn-link link-button";
    button.textContent = text;
    button.setAttribute("aria-label", label);
    return button;
}
