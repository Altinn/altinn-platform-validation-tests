import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";

// Infoportalen har språket i stien (/nn/, /en/). Bokmål er verifisert mot at23, tt02 og prod,
// nynorsk og engelsk mot /nn/ og /en/ i at23 (21. desember 2026).
const FINN_SKJEMA: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Finn skjema eller tjeneste",
    [Sprak.Nynorsk]: "Finn skjema eller teneste",
    [Sprak.Engelsk]: "Find form and service",
};
const ALLE_TJENESTER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Alle tjenester",
    [Sprak.Nynorsk]: "Alle tenester",
    [Sprak.Engelsk]: "All services",
};
const ALLE_ETATER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Alle etater",
    [Sprak.Nynorsk]: "Alle etatar",
    [Sprak.Engelsk]: "All providers",
};

/**
 * Skjemaoversikten i infoportalen, med fanene for alle tjenester og alle etater og søket. Den er
 * åpen, så den kan brukes uten å logge inn.
 */
export class InfoportalSkjemaoversiktPom {
    // Altinns eget domene, som at23.altinn.cloud og tt02.altinn.no, sender videre til infoportalen.
    readonly altinnUrl: string;

    // Snarveien på forsiden til infoportalen.
    readonly finnSkjemaLink: Locator;

    readonly sokefelt: Locator;
    readonly alleTjenesterTab: Locator;
    readonly alleEtaterTab: Locator;
    readonly valgtFane: Locator;

    constructor(
        private page: Page,
        private infoportal: string,
        sprak: Sprak,
    ) {
        this.altinnUrl = infoportal.replace("://info.", "://");

        const hovedinnhold = page.getByRole("main");
        this.finnSkjemaLink = hovedinnhold.getByRole("link", { name: FINN_SKJEMA[sprak], exact: true });
        this.sokefelt = hovedinnhold.getByRole("searchbox");
        this.alleTjenesterTab = hovedinnhold.getByRole("tab", { name: ALLE_TJENESTER[sprak], exact: true });
        this.alleEtaterTab = hovedinnhold.getByRole("tab", { name: ALLE_ETATER[sprak], exact: true });
        this.valgtFane = hovedinnhold.getByRole("tabpanel");
    }

    async gaTilAltinn() {
        await this.page.goto(this.altinnUrl);
    }

    async assertPaForsidenTilInfoportalen() {
        await expect(this.page, "Står på forsiden til infoportalen").toHaveURL(`${this.infoportal}/`);
        await expect(this.finnSkjemaLink, "Forsiden har snarveien til skjemaoversikten").toBeVisible();
    }

    /** Følger snarveien på forsiden, og står på siden den går til. */
    async gaTilFraForsiden() {
        const adresse = await this.finnSkjemaLink.getAttribute("href");
        if (!adresse) {
            throw new Error("Snarveien til skjemaoversikten har ingen adresse.");
        }

        await this.finnSkjemaLink.click();
        await expect(this.page, "Står på skjemaoversikten").toHaveURL(new URL(adresse, this.infoportal).href);
    }

    /**
     * Velger `fane`, og venter til den er valgt. Fanene virker først når siden er hydrert, og et
     * klikk før det gjør ingenting, så klikket prøves på nytt.
     */
    async velgFane(fane: Locator) {
        await expect(async () => {
            await fane.click();
            await expect(fane).toHaveAttribute("aria-selected", "true", { timeout: 1_000 });
        }, "Fanen er valgt").toPass({ timeout: 15_000 });
    }

    /** Fanen som er valgt, viser lenker, til kategoriene eller til etatene. */
    async assertFanenHarLenker() {
        await expect(this.valgtFane.getByRole("link").first(), "Fanen viser lenker").toBeVisible();
    }

    async sok(tekst: string) {
        await this.sokefelt.fill(tekst);
        await this.sokefelt.press("Enter");
    }

    /** Søket har gitt minst ett treff med `tekst` i navnet. */
    async assertTreff(tekst: string) {
        await expect(
            this.page.getByRole("main").getByRole("link", { name: new RegExp(escapeRegex(tekst), "i") }).first(),
            `Søket ga treff på ${tekst}`,
        ).toBeVisible();
    }
}
