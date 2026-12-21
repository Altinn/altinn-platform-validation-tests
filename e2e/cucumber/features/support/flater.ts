import { defineParameterType } from "@cucumber/cucumber";

/**
 * Flatene stegene kan nevne. Rekkefølgen er den "de andre flatene" besøkes i, med
 * infoportalen sist, som i Playwright-testene.
 */
export const FLATER = ["profilen", "arbeidsflaten", "tilgangsstyring", "infoportalen"] as const;

export type Flate = (typeof FLATER)[number];

defineParameterType({
    name: "flate",
    regexp: new RegExp(FLATER.join("|")),
    transformer: (navn: string) => navn as Flate,
});
