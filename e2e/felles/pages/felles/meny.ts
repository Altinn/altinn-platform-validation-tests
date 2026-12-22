import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";

/**
 * Headermenyen kommer fra altinn-components, og flatene tar i bruk den nye menyen hver for
 * seg og ett miljø om gangen. Den gamle har menuitem-er, den nye vanlige lenker og knapper i
 * en navigation "Meny". Arbeidsflaten fikk den nye i at23 1. desember 2026 og i tt02
 * 2. desember, mens tilgangsstyring, infoportalen og prod har den gamle ennå.
 *
 * Locatorene godtar begge, så testene ikke brekker mens den nye rulles ut. Når alle flatene
 * har den nye i alle miljøene, fjernes menuitem-ene og `.or()`-ene.
 */
export class MenyPom {
    readonly menuButton: Locator;
    // Innholdet i den åpne menyen: menuitem-ene i den gamle, lenkene i den nye.
    readonly menuItems: Locator;

    // "Altinn"-logoen i headeren går til infoportalens forside på alle flatene.
    readonly altinnLink: Locator;

    readonly innboksMenuItem: Locator;
    readonly profilMenuItem: Locator;
    readonly tilgangsstyringMenuItem: Locator;
    // Går til skjemaoversikten i infoportalen.
    readonly skjemaoversiktMenuItem: Locator;
    readonly languageMenuItem: Locator;

    // Den nye menyen avgrenses til headeren fordi sidemenyen og brødsmulestien har lenker
    // med de samme navnene.
    private readonly nyMeny: Locator;

    constructor(private page: Page) {
        // Avgrenset til headeren, så en annen "Meny"-knapp på siden ikke gir strict mode-feil.
        this.menuButton = page.getByRole("banner").getByRole("button", { name: /^(meny|menu)$/i });
        this.nyMeny = page.getByRole("banner").getByRole("navigation", { name: /^(meny|menu)$/i });
        this.menuItems = page.getByRole("menuitem").or(this.nyMeny.getByRole("link"));

        this.altinnLink = page.getByRole("link", { name: "Altinn", exact: true });

        // Hele navnet på et av språkene, uavhengig av store og små bokstaver. I den nye menyen
        // er valget en lenke eller en knapp, i den gamle alltid et menuitem.
        const menuItem = (rolle: "link" | "button", ...navn: string[]) => {
            const name = new RegExp(`^(${navn.join("|")})$`, "i");
            return page.getByRole("menuitem", { name }).or(this.nyMeny.getByRole(rolle, { name }));
        };
        this.innboksMenuItem = menuItem("link", "innboks", "inbox");
        this.profilMenuItem = menuItem("link", "din profil", "your profile");
        this.tilgangsstyringMenuItem = menuItem("link", "tilgangsstyring", "access management");
        this.skjemaoversiktMenuItem = menuItem("link", "alle skjema og tjenester", "alle skjema og tenester", "all forms and services");
        this.languageMenuItem = menuItem("button", "språk/language");
    }

    /**
     * Venter på at knappen er aktivert og ikke bare synlig. Headeren rendrer den
     * `disabled` mens den henter det den trenger, og `click()` blokkerer da uten
     * egen timeout til testen har brukt opp tiden sin. Det har skjedd, se
     * `helpers/junitparser/example-junit-report.xml`.
     *
     * Klikket prøves på nytt til menyen er åpen. Infoportalen rendrer knappen før
     * siden er hydrert, og et klikk før det åpner ingenting.
     */
    async clickMenuButton() {
        await expect(
            this.menuButton,
            "Menyknappen i hovednavigasjonen er klar"
        ).toBeEnabled({ timeout: 15_000 });

        await expect(async () => {
            await this.menuButton.click();
            await expect(this.menuItems.first()).toBeVisible({ timeout: 2_000 });
        }, "Menyen åpner seg").toPass({ timeout: 15_000 });
    }

    async gaTilForsiden() {
        await this.altinnLink.click();
    }

    async gaTilInnboks() {
        await this.clickMenuButton();
        await this.innboksMenuItem.click();
    }

    async gaTilProfil() {
        await this.clickMenuButton();
        await this.profilMenuItem.click();
    }

    async gaTilTilgangsstyring() {
        await this.clickMenuButton();
        await this.tilgangsstyringMenuItem.click();
    }

    async gaTilSkjemaoversikt() {
        await this.clickMenuButton();
        await this.skjemaoversiktMenuItem.click();
    }

    /**
     * Menyknappen i hovednavigasjonen finnes bare når brukeren er innlogget;
     * utlogget står det "Logg inn" der i stedet. Sjekker at den er aktivert, slik at
     * innlogget betyr en header som er til å bruke og ikke bare en som er rendret.
     */
    async assertLoggedIn() {
        await expect(
            this.menuButton,
            "Menyknappen i hovednavigasjonen er klar"
        ).toBeEnabled({ timeout: 15_000 });
    }

    async setLanguage(language: Sprak) {
        await this.clickMenuButton();
        await this.languageMenuItem.click();

        // Språkvalgene har ikke id-er, så de velges på rollen sin: menuitemradio i den gamle
        // menyen, knapper i den nye.
        const name = languageLabels[language];
        await this.page.getByRole("menuitemradio", { name })
            .or(this.nyMeny.getByRole("button", { name }))
            .click();
    }
}

// Tilgangsstyring kaller språkene "Norsk (bokmål)" og "Norsk (nynorsk)", arbeidsflaten og
// infoportalen bare "Bokmål" og "Nynorsk".
const languageLabels: Record<Sprak, RegExp> = {
    [Sprak.Bokmaal]: /^(norsk \(bokmål\)|bokmål)$/i,
    [Sprak.Nynorsk]: /^(norsk \(nynorsk\)|nynorsk)$/i,
    [Sprak.Engelsk]: /^english$/i,
};
