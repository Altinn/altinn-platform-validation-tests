import { DataTable, Then, When } from "@cucumber/cucumber";
import { expect } from "felles/helpers/expect";
import { TilgangsstyringSide } from "felles/pages/tilgangsstyring/forside";

import { side } from "../support/tilgangsstyring";
import { AltinnWorld } from "../support/world";

// Navigasjon

When("jeg går til {side} via sidemenyen", async function (this: AltinnWorld, til: TilgangsstyringSide) {
    await this.sider.tilgangsstyring.sidemenyLenke(til).click();
});

When("jeg går til {side} via forsiden", async function (this: AltinnWorld, til: TilgangsstyringSide) {
    await this.sider.tilgangsstyring.forsideLenke(til).click();
});

Then("er jeg på {side}", async function (this: AltinnWorld, pa: TilgangsstyringSide) {
    await this.sider.tilgangsstyring.assertPaSide(pa);
});

Then("er sidetittelen {string}", async function (this: AltinnWorld, tittel: string) {
    await expect(this.page, `Sidetittelen er ${tittel}`).toHaveTitle(tittel);
});

// Navnene står i rekkefølgen i sidemenyen. Sidemenyen kan ha flere lenker enn de som er
// nevnt, og navnet på en lenke kan ha mer tekst, som telleren på Forespørsler.
Then("sidemenyen har lenkene:", async function (this: AltinnWorld, tabell: DataTable) {
    const navn = tabell.raw().map(([lenke]) => lenke);
    await expect(this.sider.tilgangsstyring.sidemeny.getByRole("link"), "Sidemenyen har lenkene").toContainText(navn);
});

Then("{side} er markert i sidemenyen", async function (this: AltinnWorld, markert: TilgangsstyringSide) {
    const { tilgangsstyring } = this.sider;
    await expect(tilgangsstyring.aktivtMenypunkt, "Ett menypunkt er markert").toHaveCount(1);
    await expect(tilgangsstyring.sidemenyLenke(markert), `${markert} er markert`).toHaveAttribute("aria-current", "page");
});

Then("viser forsiden snarveiene, i denne rekkefølgen:", async function (this: AltinnWorld, tabell: DataTable) {
    const { tilgangsstyring } = this.sider;
    const snarveier = tabell.hashes();

    for (const { side: navn, beskrivelse } of snarveier) {
        await expect(tilgangsstyring.forsideLenke(side(navn)), `Snarveien til ${navn} har beskrivelsen`).toContainText(beskrivelse);
    }
    await expect(
        tilgangsstyring.innholdslenker,
        "Snarveiene står i rekkefølgen i tabellen",
    ).toContainText(snarveier.map(({ beskrivelse }) => beskrivelse));
});

When("jeg åpner Hjelpesider fra sidemenyen", async function (this: AltinnWorld) {
    this.nyFane = await this.sider.tilgangsstyring.apneHjelpesider();
});

Then("åpnes hjelpesidene om tilgang og fullmakt i en ny fane", async function (this: AltinnWorld) {
    const fane = this.nyFane;
    if (!fane) {
        throw new Error("Steget trenger fanen; åpne Hjelpesider først.");
    }

    const adresse = await this.sider.tilgangsstyring.hjelpesiderLink.getAttribute("href");
    if (!adresse) {
        throw new Error("Hjelpesider i sidemenyen har ingen adresse.");
    }
    await expect(fane, "Fanen har adressen til hjelpesidene").toHaveURL(adresse);
    await expect(fane.getByRole("heading", { level: 1 }), "Hjelpesiden er lastet").toBeVisible();
});

When("jeg åpner hovedmenyen", async function (this: AltinnWorld) {
    await this.sider.meny.clickMenuButton();
});

Then("har den lenker til innboksen, profilen og tilgangsstyring", async function (this: AltinnWorld) {
    const { meny } = this.sider;
    await expect(meny.innboksMenuItem, "Hovedmenyen har Innboks").toBeVisible();
    await expect(meny.profilMenuItem, "Hovedmenyen har Din profil").toBeVisible();
    await expect(meny.tilgangsstyringMenuItem, "Hovedmenyen har Tilgangsstyring").toBeVisible();
});

// Brukere

Then("viser siden listen over andre med fullmakt", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.andreMedFullmaktHeading, "Lista over andre med fullmakt vises").toBeVisible();
});

Then("jeg kan søke etter personer og virksomheter", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.sokefelt, "Søkefeltet kan brukes").toBeEditable();
});

Then("jeg kan legge til en ny bruker", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.nyBrukerButton, "Ny bruker kan klikkes").toBeEnabled();
});

When("jeg åpner dialogen for ny bruker", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyring.brukere.apneNyBrukerDialog();
});

Then("kan jeg velge mellom å legge til en person og en virksomhet, med person valgt", async function (this: AltinnWorld) {
    const { brukere } = this.sider.tilgangsstyring;
    await expect(brukere.personTab, "Fanen Person er valgt").toHaveAttribute("aria-selected", "true");
    await expect(brukere.virksomhetTab, "Fanen Virksomhet vises").toBeVisible();
});

Then("ber dialogen om fødselsnummer eller brukernavn og etternavn", async function (this: AltinnWorld) {
    const { brukere } = this.sider.tilgangsstyring;
    await expect(brukere.fodselsnummerInput, "Feltet for fødselsnummer eller brukernavn vises").toBeEditable();
    await expect(brukere.etternavnInput, "Feltet for etternavn vises").toBeEditable();
});

When("jeg fyller inn fødselsnummeret {string} og etternavnet {string}", async function (
    this: AltinnWorld,
    fodselsnummer: string,
    etternavn: string,
) {
    const { brukere } = this.sider.tilgangsstyring;
    await brukere.fodselsnummerInput.fill(fodselsnummer);
    await brukere.etternavnInput.fill(etternavn);
});

Then("sier dialogen at fødselsnummeret må ha 11 siffer", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyring.brukere.assertFodselsnummerHarFeilLengde();
});

Then("jeg kan ikke legge til personen ennå", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.leggTilPersonButton, "Legg til person er ikke aktiv").toBeDisabled();
});

When("jeg velger å legge til en virksomhet", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyring.brukere.virksomhetTab.click();
});

Then("ber dialogen om organisasjonsnummer", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.organisasjonsnummerInput, "Feltet for organisasjonsnummer vises").toBeEditable();
});

When("jeg fyller inn organisasjonsnummeret {string}", async function (this: AltinnWorld, organisasjonsnummer: string) {
    await this.sider.tilgangsstyring.brukere.organisasjonsnummerInput.fill(organisasjonsnummer);
});

Then("viser dialogen ingen virksomhet", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.virksomhetFunnet, "Ingen virksomhet er funnet").toBeHidden();
});

Then("viser dialogen at jeg legger til {string}", async function (this: AltinnWorld, navn: string) {
    await this.sider.tilgangsstyring.brukere.assertVirksomhetFunnet(navn);
});

Then("jeg kan ikke legge til virksomheten ennå", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.leggTilVirksomhetButton, "Legg til virksomhet er ikke aktiv").toBeDisabled();
});

Then("jeg kan legge til virksomheten", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyring.brukere.leggTilVirksomhetButton, "Legg til virksomhet er aktiv").toBeEnabled();
});
