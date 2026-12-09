// The Spesial-caser tab: test subjects that testudo cannot search for, as
// cards with their test data in the chosen environment, links to Altinn, and
// where the data comes from. The cases are in special-cases.js. Data is
// written with textContent, never as HTML.

import { copyable, element } from "./dom.js";
import { specialCases } from "./special-cases.js";

/**
 * Shows the special cases for an environment.
 *
 * @param {HTMLElement} container Where the cards go.
 * @param {string} env The environment, e.g. tt02.
 */
export function renderSpecialCases(container, env) {
    container.replaceChildren(...specialCases.map((specialCase) => caseCard(specialCase, env)));
}

/**
 * Makes the card for a special case.
 *
 * @param {import("./special-cases.js").SpecialCase} specialCase The case.
 * @param {string} env The environment.
 * @returns {HTMLElement} The card.
 */
function caseCard(specialCase, env) {
    const card = element("section", "card card-body");
    card.id = `case-${specialCase.id}`;

    card.append(element("h3", "h5 mb-1", specialCase.title), element("p", "text-body-secondary mb-0", specialCase.summary));

    const use = element("p", "small mt-3 mb-0");
    use.append(element("span", "text-body-secondary text-uppercase", "Til test av"), " ", specialCase.use);
    card.append(use);

    const subjects = specialCase.subjects[env] ?? [];
    if (subjects.length > 0) {
        const grid = element("div", "subjects mt-3");
        grid.append(...subjects.map(subjectCard));
        card.append(grid);
    } else {
        const elsewhere = Object.keys(specialCase.subjects);
        const text = elsewhere.length > 0
            ? `Ingen testdata i ${env}. Finnes i ${elsewhere.join(", ")}: bytt miljø øverst til høyre.`
            : "Ingen testdata ennå.";
        card.append(element("p", "bg-body-tertiary rounded p-3 mt-3 mb-0 text-body-secondary", text));
    }
    if (specialCase.missing) {
        card.append(element("p", "small text-body-secondary mt-2 mb-0", specialCase.missing));
    }

    const links = specialCase.links(env).filter((link) => link.href);
    if (links.length > 0) {
        const row = element("div", "d-flex flex-wrap gap-2 mt-3");
        for (const link of links) {
            row.append(externalLink(link, "btn btn-sm btn-outline-secondary"));
        }
        card.append(row);
    }

    const sources = element("p", "small text-body-secondary mt-3 mb-0");
    sources.append("Kilde: ");
    specialCase.sources.forEach((source, i) => {
        if (i > 0) {
            sources.append(" · ");
        }
        sources.append(externalLink(source, ""));
    });
    card.append(sources);
    return card;
}

/**
 * Makes the box for one test subject: what it is, its identifiers with Copy,
 * and a note.
 *
 * @param {import("./special-cases.js").Subject} subject The subject.
 * @returns {HTMLElement} The box.
 */
function subjectCard(subject) {
    const box = element("div", "border rounded bg-body-tertiary p-3");
    box.append(element("p", "fw-semibold mb-1", subject.title));
    const list = element("dl", "fields small mb-0");
    for (const fact of subject.facts) {
        const dd = element("dd", "");
        dd.append(fact.copy ? copyable(fact.value, fact.label, "font-monospace") : fact.value);
        list.append(element("dt", "", fact.label), dd);
    }
    box.append(list);
    if (subject.note) {
        box.append(element("p", "small text-body-secondary mt-2 mb-0", subject.note));
    }
    return box;
}

/**
 * Makes a link that opens in a new tab.
 *
 * @param {import("./special-cases.js").Link} link The link.
 * @param {string} className The classes.
 * @returns {HTMLAnchorElement} The link.
 */
function externalLink(link, className) {
    const a = element("a", className, `${link.text} ↗`);
    a.href = link.href;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
    return a;
}
