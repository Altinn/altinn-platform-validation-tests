import { defineParameterType } from "@cucumber/cucumber";
import { TilgangsstyringSide } from "felles/pages/tilgangsstyring/forside";

/**
 * Sidene i tilgangsstyring med navnene de har i sidemenyen, så scenariene kan nevne dem
 * som {side}. Page objectet finner dem på href, så navnene brukes bare her.
 */
const SIDER: Record<string, TilgangsstyringSide> = {
    "Tilgangsstyring": "forside",
    "Forespørsler": "foresporsler",
    "Brukere": "brukere",
    "Fullmakter": "fullmakter",
    "Fullmakter hos andre": "fullmakterHosAndre",
    "Samtykke- og fullmaktsavtaler": "samtykkeOgFullmaktsavtaler",
};

/** Siden med `navn` i sidemenyen, for tabeller, der parametertypene ikke gjelder. */
export function side(navn: string): TilgangsstyringSide {
    const funnet = SIDER[navn];
    if (!funnet) {
        throw new Error(`Ukjent side i tilgangsstyring: ${navn}. Sidene står i features/support/tilgangsstyring.ts.`);
    }
    return funnet;
}

defineParameterType({
    name: "side",
    regexp: new RegExp(Object.keys(SIDER).join("|")),
    transformer: side,
});
