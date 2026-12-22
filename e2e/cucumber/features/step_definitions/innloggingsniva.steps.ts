import { Given, Then, When } from "@cucumber/cucumber";
import { expect } from "felles/helpers/expect";
import { innloggetBruker } from "felles/helpers/sesjonsdata";
import { REDIRECT_TIMEOUT } from "felles/pages/felles/navigasjon";

import { FLATER } from "../support/flater";
import { gjeldendeApp, huskInstansen, NivaApp, velgApp } from "../support/innloggingsniva";
import { AltinnWorld } from "../support/world";

/**
 * Den selvidentifiserte brukeren, én per miljø. Adressen er på example.com, så ingen får
 * engangskodene, og brukeren ble opprettet første gang den logget inn.
 */
function selvidentifisertEpost(world: AltinnWorld): string {
    return `platform-validation-si-${world.parameters.miljo}@example.com`;
}

When("jeg logger inn med TestID fra {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await this.sider.innlogging.loggInnFraDyplenke(velgApp(this, navn).url, this.user, "betydelig");
});

When("jeg logger inn med TestID på nivå høyt fra {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await this.sider.innlogging.loggInnFraDyplenke(velgApp(this, navn).url, this.user, "hoyt");
});

When("jeg logger inn som selvidentifisert bruker fra {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await this.sider.innlogging.loggInnSomSelvidentifisert(velgApp(this, navn).url, selvidentifisertEpost(this));
});

// Fortsetter i ID-porten, der en app har sendt brukeren.
When("jeg logger inn med TestID på nivå høyt", async function (this: AltinnWorld) {
    await this.sider.innlogging.loggInnMedTestId(this.user, "hoyt");
});

Given("at jeg er innlogget med TestID i {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await this.sider.innlogging.loggInnFraDyplenke(velgApp(this, navn).url, this.user, "betydelig");
    await assertInnloggetIAppen(this);
});

Given("at jeg er innlogget som selvidentifisert bruker i {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await this.sider.innlogging.loggInnSomSelvidentifisert(velgApp(this, navn).url, selvidentifisertEpost(this));
    await assertInnloggetSomSelvidentifisert(this);
});

When("jeg åpner {app}", async function (this: AltinnWorld, navn: NivaApp) {
    await velgApp(this, navn).navigateTo();
});

Then("er jeg innlogget i appen", async function (this: AltinnWorld) {
    await assertInnloggetIAppen(this);
});

Then("er jeg innlogget i appen som selvidentifisert bruker", async function (this: AltinnWorld) {
    await assertInnloggetSomSelvidentifisert(this);
});

Then("Altinn-tokenet har innloggingsnivå {int}", async function (this: AltinnWorld, niva: number) {
    const { authLvl } = await innloggetBruker(this.page);
    expect(authLvl, `Altinn-tokenet har innloggingsnivå ${niva}`).toBe(String(niva));
});

// En app sender brukeren til nivå høyt uansett hvilket nivå den selv krever: app-frontend-react
// ber om idporten-loa-high (getUpgradeAuthLevelUrl). ID-porten tilbyr da bare metodene på nivå høyt.
Then("sender appen meg til ID-porten for å logge inn på nivå høyt", async function (this: AltinnWorld) {
    const { innlogging } = this.sider;
    await expect(innlogging.testIdHoytNivaaLink, "ID-porten tilbyr TestID på nivå høyt").toBeVisible({
        timeout: REDIRECT_TIMEOUT,
    });
    await expect(innlogging.testIdBetydeligNivaaLink, "ID-porten tilbyr ikke TestID på nivå betydelig").toHaveCount(0);
});

Then("jeg er innlogget på alle flatene", async function (this: AltinnWorld) {
    for (const flate of FLATER) {
        await this.flater[flate].gaTilDirekte();
        await this.flater[flate].assertInnlogget();
    }
});

/**
 * Appen har opprettet en instans og viser den for testbrukeren. Instansen huskes før resten
 * sjekkes, så den slettes også om sjekkene feiler.
 */
async function assertInnloggetIAppen(world: AltinnWorld) {
    const app = gjeldendeApp(world);
    await app.assertPaInstans();
    await huskInstansen(world, app);
    await app.assertLoggedIn(world.user);
}

/** Som `assertInnloggetIAppen`, for den selvidentifiserte brukeren, som headeren viser med e-posten. */
async function assertInnloggetSomSelvidentifisert(world: AltinnWorld) {
    const app = gjeldendeApp(world);
    await app.assertPaInstans();
    await huskInstansen(world, app);

    const epost = selvidentifisertEpost(world);
    await expect(app.presentationHeading, "Appen er lastet").toContainText(app.visningsnavn);
    await expect(app.header, `Headeren viser ${epost}`).toContainText(epost, { ignoreCase: true });
}
