// The Spesial-caser tab: test subjects that testudo cannot search for, as
// cards with their test data in the chosen environment, links to Altinn, and
// where the data comes from. The cases are in special-cases.js. Data is
// written with textContent, never as HTML.

import { icon } from "./icons.js";
import { copyButton } from "./roles.js";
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
    const card = element("section", "ds-card special-case");
    card.dataset.color = "neutral";
    card.id = `case-${specialCase.id}`;

    const head = element("div", "special-head");
    const badge = element("span", "special-icon");
    badge.append(icon(specialCase.icon));
    const titles = element("div", "");
    titles.append(element("h3", "head", specialCase.title), element("p", "subtle", specialCase.summary));
    head.append(badge, titles);
    card.append(head);

    const use = element("p", "small special-use");
    use.append(element("span", "overline", "Til test av"), " ", specialCase.use);
    card.append(use);

    const subjects = specialCase.subjects[env] ?? [];
    if (subjects.length > 0) {
        const grid = element("div", "subjects");
        grid.append(...subjects.map(subjectCard));
        card.append(grid);
    } else {
        const elsewhere = Object.keys(specialCase.subjects);
        const text = elsewhere.length > 0
            ? `Ingen testdata i ${env}. Finnes i ${elsewhere.join(", ")}: bytt miljø øverst til høyre.`
            : "Ingen testdata ennå.";
        card.append(element("p", "special-empty", text));
    }
    if (specialCase.missing) {
        card.append(element("p", "hint", specialCase.missing));
    }

    const links = specialCase.links(env).filter((link) => link.href);
    if (links.length > 0) {
        const row = element("div", "special-links");
        for (const link of links) {
            row.append(externalLink(link, "ds-button", "secondary"));
        }
        card.append(row);
    }

    const sources = element("p", "small subtle special-sources");
    sources.append("Kilde: ");
    specialCase.sources.forEach((source, i) => {
        if (i > 0) {
            sources.append(" · ");
        }
        sources.append(externalLink(source, "ds-link"));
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
    const box = element("div", "subject");
    box.append(element("p", "subject-title", subject.title));
    const list = element("dl", "fields");
    for (const fact of subject.facts) {
        const dd = element("dd", "");
        dd.append(element("span", fact.copy ? "mono" : "", fact.value));
        if (fact.copy) {
            dd.append(copyButton(fact.value, fact.label));
        }
        list.append(element("dt", "", fact.label), dd);
    }
    box.append(list);
    if (subject.note) {
        box.append(element("p", "hint", subject.note));
    }
    return box;
}

/**
 * Makes a link that opens in a new tab.
 *
 * @param {import("./special-cases.js").Link} link The link.
 * @param {string} className The classes.
 * @param {string} [variant] The button variant, for a link that looks like a button.
 * @returns {HTMLAnchorElement} The link.
 */
function externalLink(link, className, variant) {
    const a = element("a", className, `${link.text} ↗`);
    a.href = link.href;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
    if (variant) {
        a.dataset.variant = variant;
        a.dataset.size = "sm";
    }
    return a;
}

/**
 * Makes an element with classes and text.
 *
 * @param {string} tag The tag, e.g. div.
 * @param {string} className The classes.
 * @param {string} [text] The text.
 * @returns {HTMLElement} The element.
 */
function element(tag, className, text) {
    const e = document.createElement(tag);
    if (className) {
        e.className = className;
    }
    if (text !== undefined) {
        e.textContent = text;
    }
    return e;
}
