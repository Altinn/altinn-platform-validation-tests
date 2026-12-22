import { Locator, Page } from "@playwright/test";

import { TestUser } from "../../config/environment";
import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";
import { CookiebannerPom } from "../felles/cookiebanner";
import { MenyPom } from "../felles/meny";
import { assertFlateUtlogget } from "../felles/utlogget";
import { TilgangsstyringBrukerePom } from "./brukere";

// Brukes også av `InnloggingPom`, så stien står ett sted.
export const tilgangsstyringUrl = (tilgangsstyring: string) => `${tilgangsstyring}/accessmanagement/ui`;

// landing_page.phase_out_dialog_button på bokmål, nynorsk og engelsk. Dialogen kan komme før
// brukeren har valgt språk, så knappen matches på alle.
const OK_SKJONNER = /^(Ok, skjønner|Ok, skjønar|OK, got it)$/;

/**
 * Lukker dialogen om at Altinn-rollene fases ut når den står i veien. Forsiden i tilgangsstyring
 * i tt02 viser den i desember 2026 til en bruker som står på en virksomhet, til den er lukket én
 * gang i nettleseren. Den dukker opp etter at siden har lastet, så det er Playwright som lukker
 * den før neste handling, slik en bruker ville gjort.
 */
export async function lukkDialogOmRolleutfasing(page: Page) {
    const knapp = page.getByRole("dialog").getByRole("button", { name: OK_SKJONNER });
    await page.addLocatorHandler(knapp, () => knapp.click());
}

/**
 * Sidene i sidemenyen, med stien etter /accessmanagement/ui. Stiene er fra amUIPath og
 * ConsentPath i tilgangsstyring, og forsiden har ingen.
 */
export const TILGANGSSTYRING_SIDER = {
    forside: "",
    foresporsler: "/requests",
    brukere: "/users",
    fullmakter: "/poa-overview",
    fullmakterHosAndre: "/received-from",
    samtykkeOgFullmaktsavtaler: "/consent/active",
} as const;

export type TilgangsstyringSide = keyof typeof TILGANGSSTYRING_SIDER;

// Navnene på sidene, i sidemenyen og som tittel på snarveiene på forsiden. Bokmål er
// verifisert mot AT23 og TT02; nynorsk og engelsk er fra oversettelsene i tilgangsstyring.
const SIDENAVN: Record<TilgangsstyringSide, Record<Sprak, string>> = {
    forside: {
        [Sprak.Bokmaal]: "Tilgangsstyring",
        [Sprak.Nynorsk]: "Tilgangsstyring",
        [Sprak.Engelsk]: "Access management",
    },
    foresporsler: {
        [Sprak.Bokmaal]: "Forespørsler",
        [Sprak.Nynorsk]: "Førespurnader",
        [Sprak.Engelsk]: "Requests",
    },
    brukere: {
        [Sprak.Bokmaal]: "Brukere",
        [Sprak.Nynorsk]: "Brukarar",
        [Sprak.Engelsk]: "Users",
    },
    fullmakter: {
        [Sprak.Bokmaal]: "Fullmakter",
        [Sprak.Nynorsk]: "Fullmakter",
        [Sprak.Engelsk]: "Powers of attorney",
    },
    fullmakterHosAndre: {
        [Sprak.Bokmaal]: "Fullmakter hos andre",
        [Sprak.Nynorsk]: "Fullmakter hos andre",
        [Sprak.Engelsk]: "Powers of attorney from others",
    },
    samtykkeOgFullmaktsavtaler: {
        [Sprak.Bokmaal]: "Samtykke- og fullmaktsavtaler",
        [Sprak.Nynorsk]: "Samtykke- og fullmaktsavtaler",
        [Sprak.Engelsk]: "Consent and power of attorney agreements",
    },
};

const HJELPESIDER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Hjelpesider",
    [Sprak.Nynorsk]: "Hjelpesider",
    [Sprak.Engelsk]: "Help pages",
};

export class TilgangsstyringForsidePom {
    readonly url: string;

    // Lenkene i sidemenyen finnes på href, som er den samme uansett språk. Navnet
    // får en teller når brukeren har ubehandlede forespørsler, og sidemenyen har
    // ingen test-id-er.
    readonly sidemeny: Locator;
    readonly foresporslerLink: Locator;
    readonly brukereLink: Locator;
    readonly fullmakterLink: Locator;
    readonly fullmakterHosAndreLink: Locator;
    readonly samtykkeOgFullmaktsavtalerLink: Locator;
    // Går til infoportalen, i en ny fane, og blir aldri markert som aktiv.
    readonly hjelpesiderLink: Locator;
    // Siden brukeren står på, markert med aria-current.
    readonly aktivtMenypunkt: Locator;

    // Lenkene i hovedinnholdet, snarveiene på forsiden blant dem.
    readonly innholdslenker: Locator;

    readonly brukere: TilgangsstyringBrukerePom;

    constructor(
        private page: Page,
        tilgangsstyring: string,
        private sprak: Sprak,
        readonly meny = new MenyPom(page),
        readonly cookiebanner = new CookiebannerPom(page),
    ) {
        this.url = tilgangsstyringUrl(tilgangsstyring);

        this.sidemeny = page.getByRole("complementary");
        this.foresporslerLink = this.sidemenyLenke("foresporsler");
        this.brukereLink = this.sidemenyLenke("brukere");
        this.fullmakterLink = this.sidemenyLenke("fullmakter");
        this.fullmakterHosAndreLink = this.sidemenyLenke("fullmakterHosAndre");
        this.samtykkeOgFullmaktsavtalerLink = this.sidemenyLenke("samtykkeOgFullmaktsavtaler");
        this.hjelpesiderLink = this.sidemeny.getByRole("link", { name: HJELPESIDER[sprak] });
        this.aktivtMenypunkt = this.sidemeny.locator("a[aria-current=\"page\"]");

        this.innholdslenker = page.getByRole("main").getByRole("link");

        this.brukere = new TilgangsstyringBrukerePom(page, sprak);
    }

    /** Lenken til `side` i sidemenyen. */
    sidemenyLenke(side: TilgangsstyringSide): Locator {
        return this.sidemeny.locator(`a[href="/accessmanagement/ui${TILGANGSSTYRING_SIDER[side]}"]`);
    }

    /**
     * Snarveien til `side` på forsiden, funnet på tittelen. Navnet på lenken er tittelen
     * og beskrivelsen etter hverandre, så den finnes på tittelen alene, og "Fullmakter"
     * treffer ikke "Fullmakter hos andre".
     */
    forsideLenke(side: TilgangsstyringSide): Locator {
        return this.page
            .getByRole("main")
            .getByRole("link")
            .filter({ has: this.page.getByText(SIDENAVN[side][this.sprak], { exact: true }) });
    }

    async navigateTo() {
        await this.page.goto(this.url, { waitUntil: "commit" });
    }

    /**
     * Sjekker at brukeren står på `side`: adressen er sidens, og siden har en
     * hovedoverskrift. Overskriften sjekkes ikke mot navnet til brukeren: i prod er den
     * "Dine forespørsler" på Forespørsler, i AT23 og TT02 "Forespørsler for <navn>"
     * (21. desember 2026).
     */
    async assertPaSide(side: TilgangsstyringSide) {
        const adresse = new RegExp(`^${escapeRegex(this.url + TILGANGSSTYRING_SIDER[side])}/?(\\?.*)?$`);
        await expect(this.page, `Adressen er siden ${side}`).toHaveURL(adresse);
        await expect(this.page.getByRole("heading", { level: 1 }), "Siden har en hovedoverskrift").toBeVisible();
    }

    /** Klikker på Hjelpesider i sidemenyen og gir fanen den åpnes i. */
    async apneHjelpesider(): Promise<Page> {
        const nyFane = this.page.context().waitForEvent("page");
        await this.hjelpesiderLink.click();
        return nyFane;
    }

    // Flatene bak innlogging svarer likt for en utlogget bruker, så påstanden
    // ligger i `assertFlateUtlogget`.
    async assertLoggedOut(user: TestUser) {
        await assertFlateUtlogget(this.page, user);
    }

    async assertLoggedIn() {
        await this.meny.assertLoggedIn();

        await expect(this.brukereLink, "Tilgangsstyringens sidemeny vises").toBeVisible();
    }

}
