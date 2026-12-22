/**
 * Språkene flatene støtter: bokmål, nynorsk og engelsk. Definert her fordi både page objects,
 * fixtures og tester trenger samme sett.
 */
export type Sprak = "nb" | "nn" | "en";

/** En tekst på alle språkene. */
export type Tekst = Record<Sprak, string>;

/** Navnene på språkene, slik de står i project-navnene og rapportene til Playwright. */
export const SPRAKNAVN: Tekst = { nb: "bokmål", nn: "nynorsk", en: "engelsk" };
