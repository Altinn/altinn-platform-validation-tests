import { Given, Then, When } from "@cucumber/cucumber";
import { expect } from "felles/helpers/expect";
import { REDIRECT_TIMEOUT } from "felles/pages/felles/navigasjon";

import { instans, mottaker, nyInstans, nyRettighetshaver, skjema } from "../support/skjema";
import { AltinnWorld } from "../support/world";

// Stegene som setter opp et skjema, logger inn og går gjennom flere flater, så de får mer enn
// standarden på ett minutt.
const OPPSETT_TIMEOUT = 3 * 60_000;

// Skjemaoversikten i infoportalen

// altinn.no i prod; at23.altinn.cloud og tt02.altinn.no i testmiljøene.
When("jeg åpner altinn.no", async function (this: AltinnWorld) {
    await this.sider.infoportalSkjemaoversikt.gaTilAltinn();
});

Then("er jeg på forsiden til infoportalen", async function (this: AltinnWorld) {
    await this.sider.infoportalSkjemaoversikt.assertPaForsidenTilInfoportalen();
});

When("jeg går til skjemaoversikten fra forsiden", async function (this: AltinnWorld) {
    await this.sider.infoportalSkjemaoversikt.gaTilFraForsiden();
});

Then("kan jeg bla i alle tjenester og alle etater", async function (this: AltinnWorld) {
    const { infoportalSkjemaoversikt: skjemaoversikt } = this.sider;
    await expect(skjemaoversikt.alleTjenesterTab, "Alle tjenester er valgt").toHaveAttribute("aria-selected", "true");
    await skjemaoversikt.assertFanenHarLenker();

    await skjemaoversikt.velgFane(skjemaoversikt.alleEtaterTab);
    await skjemaoversikt.assertFanenHarLenker();
});

When("jeg søker etter {string} i skjemaoversikten", async function (this: AltinnWorld, tekst: string) {
    await this.sider.infoportalSkjemaoversikt.sok(tekst);
});

Then("viser søket treff på {string}", async function (this: AltinnWorld, tekst: string) {
    await this.sider.infoportalSkjemaoversikt.assertTreff(tekst);
});

// Innlogging og aktørvalg i appen

Given("at jeg er daglig leder i en virksomhet", function (this: AltinnWorld) {
    [this.user] = this.testbrukere.reserver("dagligLeder", 1);
    this.log(`Daglig leder: ${this.user.name}`);
});

When("jeg åpner appen", async function (this: AltinnWorld) {
    await this.sider.app.navigateTo();
});

Then("blir jeg bedt om å logge inn", async function (this: AltinnWorld) {
    await expect(this.sider.innlogging.testIdHoytNivaaLink, "Appen har sendt meg til ID-porten").toBeVisible({
        timeout: REDIRECT_TIMEOUT,
    });
});

// Innloggingen starter på adressen til appen igjen, som en lenke fra et varsel, og går via ID-porten.
When("jeg logger inn i appen", async function (this: AltinnWorld) {
    await this.sider.innlogging.loggInnFraDyplenke(this.sider.app.url, this.user);
});

Then("spør appen hvem jeg vil sende inn for, med meg selv som et av valgene", async function (this: AltinnWorld) {
    const { app } = this.sider;
    await app.assertAktorvalg();
    await app.sokIAktorvalg(this.user);
    await expect(app.aktorvalgForPerson(this.user), `${this.user.name} er et av valgene`).toBeVisible();
});

When("jeg velger å sende inn for meg selv", async function (this: AltinnWorld) {
    await this.sider.app.aktorvalgForPerson(this.user).click();
});

Then("oppretter appen et nytt skjema for meg", async function (this: AltinnWorld) {
    const { app } = this.sider;
    await app.assertPaInstans();
    await nyInstans(this);
    await app.assertLoggedIn(this.user);
});

// Utfylling og innsending

Given("at jeg har startet et nytt skjema i appen", { timeout: OPPSETT_TIMEOUT }, async function (this: AltinnWorld) {
    await startNyttSkjema(this);
});

When("jeg går til neste side", async function (this: AltinnWorld) {
    await this.sider.app.gaTilNesteSide();
});

When("jeg fyller ut personoppslaget", async function (this: AltinnWorld) {
    await this.sider.app.fyllUtPersonoppslag(this.user);
});

When("jeg går tilbake til innboksen fra appen", async function (this: AltinnWorld) {
    await this.sider.app.gaTilbakeTilDialogen();
});

Then("viser innboksen skjemaet som utkast", async function (this: AltinnWorld) {
    const { app, arbeidsflate, arbeidsflateDialogside: dialogside } = this.sider;
    await dialogside.assertViser(instans(this), app.visningsnavn);
    await dialogside.assertStatus("utkast");
    await expect(arbeidsflate.gaTilSkjemautfyllingLink, "Utkastet kan fylles ut videre").toBeVisible();
});

When("jeg går til skjemautfyllingen fra innboksen", async function (this: AltinnWorld) {
    await this.sider.arbeidsflate.gaTilSkjemautfylling();
});

Then("er jeg på første side av skjemaet igjen", async function (this: AltinnWorld) {
    const { forsteSide } = skjema(this);
    if (!forsteSide) {
        throw new Error("Steget trenger siden skjemaet startet på; start et skjema i appen først.");
    }
    await this.sider.app.assertPaSide(instans(this), forsteSide);
});

Then("er personoppslaget fortsatt fylt ut", async function (this: AltinnWorld) {
    await this.sider.app.assertPersonoppslag(this.user);
});

When("jeg sender inn skjemaet", async function (this: AltinnWorld) {
    await this.sider.app.sendInn();
});

Then("viser appen kvitteringen, med det innsendte skjemaet som PDF", async function (this: AltinnWorld) {
    const { app } = this.sider;
    await app.assertKvittering(instans(this));
    await app.assertKvitteringHarPdf();
});

Then("viser innboksen skjemaet som til behandling, med lenke til det innsendte skjemaet", async function (this: AltinnWorld) {
    const { app, arbeidsflateDialogside: dialogside } = this.sider;
    await dialogside.assertViser(instans(this), app.visningsnavn);
    await dialogside.assertStatus("tilBehandling");
    await expect(dialogside.seInnsendtSkjemaLink, "Dialogen har lenke til det innsendte skjemaet").toBeVisible();
});

// Lista i innboksen

When("jeg går til innboksen", async function (this: AltinnWorld) {
    await this.sider.arbeidsflate.navigateTo();
});

When("jeg filtrerer innboksen på dato i dag", async function (this: AltinnWorld) {
    await this.sider.arbeidsflateDialogliste.filtrerPaDatoIDag();
});

When("jeg begrenser søket til innboksen", async function (this: AltinnWorld) {
    await this.sider.arbeidsflateDialogliste.begrensSoketTilInnboksen();
});

When("jeg utvider søket til alle mapper", async function (this: AltinnWorld) {
    await this.sider.arbeidsflateDialogliste.utvidSoketTilAlleMapper();
});

Then("står skjemaet i lista som et ulest utkast", async function (this: AltinnWorld) {
    const { arbeidsflateDialogliste: dialogliste } = this.sider;
    await dialogliste.ventPaRad(instans(this));
    await dialogliste.assertUlest(instans(this), "utkast");
});

When("jeg flytter skjemaet til papirkurven fra menyen i lista", async function (this: AltinnWorld) {
    await this.sider.arbeidsflateDialogliste.flyttTilPapirkurven(instans(this));
});

Then("står skjemaet ikke lenger i lista", async function (this: AltinnWorld) {
    await expect(this.sider.arbeidsflateDialogliste.rad(instans(this)), "Skjemaet er borte fra lista").toBeHidden();
});

Then("står skjemaet i lista, merket med at det ligger i papirkurven", async function (this: AltinnWorld) {
    const { arbeidsflateDialogliste: dialogliste } = this.sider;
    await expect(dialogliste.rad(instans(this)), "Skjemaet står i lista igjen").toBeVisible();
    await dialogliste.assertIPapirkurven(instans(this));
});

// Deling fra innboksen

Given("at jeg har et påbegynt skjema i innboksen", { timeout: OPPSETT_TIMEOUT }, async function (this: AltinnWorld) {
    await pabegyntSkjemaIInnboksen(this);
});

When("jeg velger Del og gi fullmakt på skjemaet", async function (this: AltinnWorld) {
    await this.sider.arbeidsflateDialogside.delOgGiFullmakt();
});

Then("er jeg på en enkel side for å dele skjemaet, uten sidemenyen", async function (this: AltinnWorld) {
    const { app, tilgangsstyring, tilgangsstyringInstans } = this.sider;
    await tilgangsstyringInstans.assertViser(instans(this), app.visningsnavn);
    await expect(tilgangsstyring.sidemeny, "Siden har ikke sidemenyen til tilgangsstyring").toBeHidden();
});

When("jeg gir en annen person fullmakt til skjemaet som ny bruker", async function (this: AltinnWorld) {
    await giNyBrukerFullmakt(this);
});

Then("står personen med en gang blant dem som har fullmakt til skjemaet", async function (this: AltinnWorld) {
    const person = mottaker(this);
    await expect(this.sider.tilgangsstyringInstans.bruker(person), `${person.name} har fullmakt til skjemaet`).toBeVisible();
});

// Personen går rett til instansen, som i instansiereapp.spec.ts: innboksen viser en ny fullmakt
// først etter flere minutter, se altinn-platform-validation-tests#695.
Then("personen kan åpne skjemaet i appen på mine vegne", { timeout: OPPSETT_TIMEOUT }, async function (this: AltinnWorld) {
    const person = mottaker(this);
    const { innlogging, app } = await this.nySesjon();
    await innlogging.loggInnViaTilgangsstyring(person, this.user.name);
    await app.gaTilInstans(instans(this));
    await app.assertViserInstans(instans(this));
    await app.assertPaVegneAv(person, this.user);
});

// Delingen i tilgangsstyring

Given("at jeg har delt et påbegynt skjema med en annen person fra innboksen", { timeout: OPPSETT_TIMEOUT }, async function (this: AltinnWorld) {
    const { app, arbeidsflateDialogside: dialogside, tilgangsstyringInstans } = this.sider;
    await pabegyntSkjemaIInnboksen(this);
    await dialogside.delOgGiFullmakt();
    await tilgangsstyringInstans.assertViser(instans(this), app.visningsnavn);
    await giNyBrukerFullmakt(this);
    await expect(tilgangsstyringInstans.bruker(mottaker(this)), "Skjemaet er delt").toBeVisible();
});

When("jeg går til tilgangsstyring fra menyen", async function (this: AltinnWorld) {
    await this.sider.meny.gaTilTilgangsstyring();
});

When("jeg åpner Delt fra innboks", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyringInstans.apneDeltFraInnboks();
});

Then("står skjemaet blant det som er delt fra innboks", async function (this: AltinnWorld) {
    await expect(this.sider.tilgangsstyringInstans.deltFraInnboksLenke(instans(this)), "Skjemaet er delt fra innboks").toBeVisible();
});

When("jeg åpner skjemaet derfra", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyringInstans.deltFraInnboksLenke(instans(this)).click();
});

Then("viser siden skjemaet og personen det er delt med, med sidemenyen", async function (this: AltinnWorld) {
    const { app, tilgangsstyring, tilgangsstyringInstans } = this.sider;
    const person = mottaker(this);
    await tilgangsstyringInstans.assertViser(instans(this), app.visningsnavn);
    await expect(tilgangsstyringInstans.bruker(person), `${person.name} har fullmakt til skjemaet`).toBeVisible();
    await expect(tilgangsstyring.sidemeny, "Siden har sidemenyen til tilgangsstyring").toBeVisible();
});

When("jeg går til skjemaet i innboksen derfra", async function (this: AltinnWorld) {
    await this.sider.tilgangsstyringInstans.seIInnboksLink.click();
});

/** Logger inn via en lenke til appen, som oppretter en instans, slik en lenke fra skjemaoversikten gjør. */
async function startNyttSkjema(world: AltinnWorld) {
    const { innlogging, app } = world.sider;
    await innlogging.loggInnFraDyplenke(app.url, world.user);
    await app.assertPaInstans();
    await nyInstans(world);
    await app.assertLoggedIn(world.user);
    skjema(world).forsteSide = await app.aktivSide();
}

/** Et skjema med noe fylt ut, og innboksen står på dialogen for det. */
async function pabegyntSkjemaIInnboksen(world: AltinnWorld) {
    const { app, arbeidsflateDialogside: dialogside } = world.sider;
    await startNyttSkjema(world);
    await app.gaTilNesteSide();
    await app.fyllUtPersonoppslag(world.user);
    await app.gaTilbakeTilDialogen();
    await dialogside.assertViser(instans(world), app.visningsnavn);
}

/** Gir en ny testbruker fullmakt til skjemaet fra siden for å dele det. */
async function giNyBrukerFullmakt(world: AltinnWorld) {
    const [person] = world.testbrukere.reserver("privatPersonUtenVirksomhet", 1);
    world.log(`Mottaker: ${person.name}`);
    await nyRettighetshaver(world, person);
    await world.sider.tilgangsstyringInstans.giFullmaktTilNyBruker(person);
}
