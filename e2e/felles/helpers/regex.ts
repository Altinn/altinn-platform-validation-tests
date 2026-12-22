/** `tekst` med tegnene som betyr noe i et regulært uttrykk escapet, så den matches som den står. */
export function escapeRegex(tekst: string): string {
    return tekst.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/**
 * Org.nr. slik Altinn viser det, i grupper på tre: "310 672 726". Uten `orgnr` matches alle
 * org.nr. `\b` hindrer treff inne i et lengre tall.
 */
export function orgnrRegex(orgnr?: string): RegExp {
    return new RegExp(`\\b${(orgnr?.match(/\d{3}/g) ?? ["\\d{3}", "\\d{3}", "\\d{3}"]).join("\\s")}\\b`);
}
