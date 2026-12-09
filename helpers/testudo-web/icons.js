// Icons for the page, inlined from Bootstrap Icons 1.11.3
// (https://icons.getbootstrap.com, MIT license), so the page loads nothing
// more for them.

const paths = {
    "chevron-right": [
        "M4.646 1.646a.5.5 0 0 1 .708 0l6 6a.5.5 0 0 1 0 .708l-6 6a.5.5 0 0 1-.708-.708L10.293 8 4.646 2.354a.5.5 0 0 1 0-.708",
    ],
    copy: [
        "M4 2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2zm2-1a1 1 0 0 0-1 1v8a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1V2a1 1 0 0 0-1-1zM2 5a1 1 0 0 0-1 1v8a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1v-1h1v1a2 2 0 0 1-2 2H2a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h1v1z",
    ],
    check: [
        "M13.854 3.646a.5.5 0 0 1 0 .708l-7 7a.5.5 0 0 1-.708 0l-3.5-3.5a.5.5 0 1 1 .708-.708L6.5 10.293l6.646-6.647a.5.5 0 0 1 .708 0",
    ],
};

/**
 * Makes an icon, in the colour of the text around it. It is hidden from
 * screen readers, so the text next to it must say what it means.
 *
 * @param {string} name The icon: chevron-right, copy or check.
 * @returns {SVGSVGElement} The icon.
 */
export function icon(name) {
    const ns = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS(ns, "svg");
    for (const [key, value] of Object.entries({ viewBox: "0 0 16 16", width: "1em", height: "1em", fill: "currentColor", class: "icon", "aria-hidden": "true" })) {
        svg.setAttribute(key, value);
    }
    for (const d of paths[name]) {
        const path = document.createElementNS(ns, "path");
        path.setAttribute("d", d);
        svg.append(path);
    }
    return svg;
}
