import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";

/**
 * Teksten på Brukere-undersiden oversettes, i motsetning til sidemenyen (som er
 * på href). Verifisert mot AT23 i alle tre språk, se #622.
 */
export const NY_BRUKER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Ny bruker",
    [Sprak.Nynorsk]: "Ny brukar",
    [Sprak.Engelsk]: "New user",
};
export const FODSELSNUMMER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Fødselsnummer/brukernavn",
    [Sprak.Nynorsk]: "Fødselsnummer/brukarnamn",
    [Sprak.Engelsk]: "SSN/username",
};
export const ETTERNAVN: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Etternavn",
    [Sprak.Nynorsk]: "Etternamn",
    [Sprak.Engelsk]: "Last name",
};
const LEGG_TIL_PERSON: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Legg til person",
    [Sprak.Nynorsk]: "Legg til person",
    [Sprak.Engelsk]: "Add person",
};
const GI_FULLMAKT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Gi fullmakt",
    [Sprak.Nynorsk]: "Gi fullmakt",
    [Sprak.Engelsk]: "Give new power of attorney",
};
const LUKK: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Lukk",
    [Sprak.Nynorsk]: "Lukk",
    [Sprak.Engelsk]: "Close",
};

// Søket, lista og dialogen for ny bruker. Bokmål er verifisert mot AT23 og TT02
// (21. desember 2026); nynorsk og engelsk er fra oversettelsene i
// altinn-access-management-frontend.
const SOK_ETTER_BRUKER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Søk etter person eller virksomhet",
    [Sprak.Nynorsk]: "Søk etter brukarar eller verksemder",
    [Sprak.Engelsk]: "Search for users",
};
const ANDRE_MED_FULLMAKT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Andre med fullmakt",
    [Sprak.Nynorsk]: "Andre med fullmakt",
    [Sprak.Engelsk]: "Other users with power of attorney",
};
const NY_BRUKER_DIALOG: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Legg til ny person eller virksomhet",
    [Sprak.Nynorsk]: "Legg til ny person eller verksemd",
    [Sprak.Engelsk]: "Add new person or organization",
};
const PERSON: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Person",
    [Sprak.Nynorsk]: "Person",
    [Sprak.Engelsk]: "Person",
};
const VIRKSOMHET: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Virksomhet",
    [Sprak.Nynorsk]: "Verksemd",
    [Sprak.Engelsk]: "Organization",
};
const ORGANISASJONSNUMMER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Organisasjonsnummer",
    [Sprak.Nynorsk]: "Organisasjonsnummer",
    [Sprak.Engelsk]: "Organization number",
};
const LEGG_TIL_VIRKSOMHET: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Legg til virksomhet",
    [Sprak.Nynorsk]: "Legg til verksemd",
    [Sprak.Engelsk]: "Add organization",
};
// Overskriften over virksomheten som er funnet på organisasjonsnummeret.
const DU_LEGGER_TIL: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Du legger til:",
    [Sprak.Nynorsk]: "Du legg til:",
    [Sprak.Engelsk]: "You will add:",
};
const FODSELSNUMMER_11_SIFFER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Fødselsnummer må bestå av 11 siffer",
    [Sprak.Nynorsk]: "Fødselsnummer må innahalde 11 siffer",
    [Sprak.Engelsk]: "Social security number must consist of 11 digits",
};
// Søkefeltet fikk nytt navn i altinn-access-management-frontend#2648, i AT23
// først (18. november 2026): "Søk etter tilgangspakker" ble "Søk i
// tilgangspakker", og "Search for access packages" ble "Search packages".
// Matcher begge til endringen også er i TT02 og prod.
const SOKEFELT_TILGANGSPAKKER: Record<Sprak, RegExp> = {
    [Sprak.Bokmaal]: /^Søk (etter|i) tilgangspakker$/,
    [Sprak.Nynorsk]: /^Søk (etter|i) tilgangspakkar$/,
    [Sprak.Engelsk]: /^Search (for access )?packages$/,
};

// Knappen i pakkedetaljene, scopet til ett bestemt pakkenavn via dialogen, så
// den trenger ikke matche pakkenavnet i selve knappeteksten (den varierer: noen
// ganger "Slett fullmakt for <pakke>", noen ganger bare "Slett fullmakt").
const SLETT_FULLMAKT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Slett fullmakt",
    [Sprak.Nynorsk]: "Slett fullmakt",
    [Sprak.Engelsk]: "Delete power of attorney",
};
const GI_FULLMAKT_FOR_PAKKE: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Gi fullmakt",
    [Sprak.Nynorsk]: "Gi fullmakt",
    [Sprak.Engelsk]: "Give power of attorney",
};

function dialogTittel(sprak: Sprak, navn: string): string {
    const prefiks: Record<Sprak, string> = {
        [Sprak.Bokmaal]: `Hva skal ${navn}`,
        [Sprak.Nynorsk]: `Kva skal ${navn}`,
        [Sprak.Engelsk]: `What will ${navn}`,
    };
    return prefiks[sprak];
}

export class TilgangsstyringBrukerePom {
    readonly sokefelt: Locator;
    readonly andreMedFullmaktHeading: Locator;
    readonly nyBrukerButton: Locator;

    // Dialogen for ny bruker, med en fane for person og en for virksomhet.
    readonly nyBrukerDialog: Locator;
    readonly personTab: Locator;
    readonly virksomhetTab: Locator;
    readonly fodselsnummerInput: Locator;
    readonly etternavnInput: Locator;
    readonly leggTilPersonButton: Locator;
    readonly organisasjonsnummerInput: Locator;
    readonly virksomhetFunnet: Locator;
    readonly leggTilVirksomhetButton: Locator;

    readonly giFullmaktButton: Locator;

    constructor(private page: Page, private sprak: Sprak) {
        this.sokefelt = page.getByRole("searchbox", { name: SOK_ETTER_BRUKER[sprak] });
        this.andreMedFullmaktHeading = page.getByRole("heading", { name: ANDRE_MED_FULLMAKT[sprak] });
        this.nyBrukerButton = page.getByRole("button", { name: NY_BRUKER[sprak] });

        this.nyBrukerDialog = page.getByRole("dialog", { name: NY_BRUKER_DIALOG[sprak] });
        this.personTab = this.nyBrukerDialog.getByRole("tab", { name: PERSON[sprak] });
        this.virksomhetTab = this.nyBrukerDialog.getByRole("tab", { name: VIRKSOMHET[sprak] });
        this.fodselsnummerInput = page.getByRole("textbox", { name: FODSELSNUMMER[sprak] });
        this.etternavnInput = page.getByRole("textbox", { name: ETTERNAVN[sprak] });
        this.leggTilPersonButton = page.getByRole("button", { name: LEGG_TIL_PERSON[sprak] });
        this.organisasjonsnummerInput = this.nyBrukerDialog.getByRole("textbox", { name: ORGANISASJONSNUMMER[sprak] });
        this.virksomhetFunnet = this.nyBrukerDialog.getByRole("heading", { name: DU_LEGGER_TIL[sprak] });
        this.leggTilVirksomhetButton = this.nyBrukerDialog.getByRole("button", { name: LEGG_TIL_VIRKSOMHET[sprak] });

        this.giFullmaktButton = page.getByRole("button", { name: GI_FULLMAKT[sprak] });
    }

    async apneNyBrukerDialog() {
        await this.nyBrukerButton.click();
        await expect(this.nyBrukerDialog, "Dialogen for ny bruker er åpen").toBeVisible();
    }

    /**
     * Sjekker at fødselsnummeret er avvist fordi det ikke har 11 siffer. Dialogen sjekker
     * bare lengden: 11 siffer med feil kontrollsiffer godtas til personen slås opp.
     */
    async assertFodselsnummerHarFeilLengde() {
        await expect(this.fodselsnummerInput, "Fødselsnummeret er markert som ugyldig").toHaveAttribute("aria-invalid", "true");
        await expect(
            this.nyBrukerDialog.getByText(FODSELSNUMMER_11_SIFFER[this.sprak]),
            "Dialogen sier at fødselsnummeret må ha 11 siffer",
        ).toBeVisible();
    }

    /** Sjekker at organisasjonsnummeret er slått opp, og at dialogen viser `navn`. */
    async assertVirksomhetFunnet(navn: string) {
        await expect(this.virksomhetFunnet, "Dialogen viser virksomheten som legges til").toBeVisible();
        await expect(this.nyBrukerDialog, `Virksomheten er ${navn}`).toContainText(navn);
    }

    async leggTilNyBruker(fodselsnummer: string, etternavn: string) {
        await this.nyBrukerButton.click();
        await this.fodselsnummerInput.click();
        await this.fodselsnummerInput.fill(fodselsnummer);
        await this.etternavnInput.click();
        await this.etternavnInput.fill(etternavn);
        await this.leggTilPersonButton.click();

        // Dialogen lukkes først når personen er lagret; feiler det, blir den stående med feilmeldingen.
        await expect(this.fodselsnummerInput, "Personen er lagt til").toBeHidden();
    }

    /**
     * Åpner fullmaktsdialogen og navigerer til `tilgangspakke` sin detaljvisning.
     * Samme dialog brukes både for å gi fullmakten og for å lese av den etterpå,
     * det finnes ingen egen dialog for bare å vise en tilgangspakke.
     * `tilgangspakke` er det oversatte pakkenavnet (det oversettes også, ikke bare
     * UI-teksten rundt), og bare starten trengs siden søkeresultatets knapp har
     * med antall tjenester i navnet.
     */
    async apnePakkeDetaljer(navn: string, tilgangspakke: string): Promise<PakkeDetaljerPom> {
        await this.giFullmaktButton.click();

        const dialog = this.page.getByRole("dialog", { name: dialogTittel(this.sprak, navn) });
        const sokefelt = dialog.getByRole("searchbox", { name: SOKEFELT_TILGANGSPAKKER[this.sprak] });
        await sokefelt.click();
        await sokefelt.fill(tilgangspakke);

        await dialog.getByRole("button", { name: new RegExp(`^${tilgangspakke}`, "i") }).click();

        return new PakkeDetaljerPom(dialog, this.sprak, navn, tilgangspakke);
    }
}

/** Detaljvisningen til én tilgangspakke i fullmaktsdialogen, for personen `navn`. */
export class PakkeDetaljerPom {
    readonly giFullmaktButton: Locator;
    readonly slettFullmaktButton: Locator;
    readonly lukkButton: Locator;

    constructor(
        private dialog: Locator,
        sprak: Sprak,
        private navn: string,
        private tilgangspakke: string,
    ) {
        this.giFullmaktButton = dialog.getByRole("button", { name: new RegExp(`^${GI_FULLMAKT_FOR_PAKKE[sprak]}`, "i") });
        this.slettFullmaktButton = dialog.getByRole("button", { name: new RegExp(`^${SLETT_FULLMAKT[sprak]}`, "i") });
        this.lukkButton = dialog.getByRole("button", { name: LUKK[sprak] });
    }

    async giFullmakt() {
        await this.giFullmaktButton.click();
    }

    async assertHarFullmakt() {
        await expect(this.slettFullmaktButton, `${this.tilgangspakke} er gitt til ${this.navn}`).toBeVisible();
    }

    async assertInneholderApp(appNavn: string) {
        await expect(
            this.dialog.getByText(appNavn),
            `${appNavn} vises som en av tjenestene i ${this.tilgangspakke}`,
        ).toBeVisible();
    }

    async lukk() {
        await this.lukkButton.click();
    }
}
