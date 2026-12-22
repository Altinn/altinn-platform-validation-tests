import { Given, Then, When } from "@cucumber/cucumber";
import { Virksomhet } from "felles/pages/arbeidsflate/aktorer";

import { Aktor, husk, nyttToken, tilstand } from "../support/aktorer";
import { Flate, FLATER } from "../support/flater";
import { AltinnWorld } from "../support/world";

// Navigasjon

When("jeg går til {flate} via menyen", async function (this: AltinnWorld, flate: Flate) {
    await this.flater[flate].gaTilViaMenyen();
    await assertPaFlaten(this, flate);
    this.navarendeFlate = flate;
});

// Infoportalens "Logg inn" lander på arbeidsflaten, så scenariet går videre derfra.
When("jeg logger inn med «Logg inn» i infoportalen", async function (this: AltinnWorld) {
    await this.sider.innlogging.loggInnViaArbeidsflate(this.user);
    await this.sider.meny.assertLoggedIn();
    this.navarendeFlate = "arbeidsflaten";
    await nyttToken(this);
});

// Aktørvelgeren i headeren

When("jeg velger en annen virksomhet i aktørvelgeren", async function (this: AltinnWorld) {
    await velgVirksomhet(this, "virksomheten", false);
});

Given("jeg har valgt en virksomhet i aktørvelgeren", async function (this: AltinnWorld) {
    await velgVirksomhet(this, "virksomheten", false);
});

When("jeg velger en underenhet i aktørvelgeren", async function (this: AltinnWorld) {
    await velgVirksomhet(this, "underenheten", true);
});

When("jeg velger meg selv i aktørvelgeren", async function (this: AltinnWorld) {
    await this.sider.aktorvelger.velgAktorFraHeader(this.user.name);
});

When("jeg åpner aktørvelgeren", async function (this: AltinnWorld) {
    await this.sider.aktorvelger.apneAktorliste();
});

When("jeg velger favoritten i aktørvelgeren", async function (this: AltinnWorld) {
    const funnet = await tilstand(this);
    const [favoritt] = funnet.favoritter;
    if (!favoritt) {
        throw new Error("Steget trenger en favoritt; legg til favoritter i profilen først.");
    }
    funnet.valgte.favoritten = favoritt;
    await this.sider.aktorvelger.velgVirksomhet(favoritt);
});

Then("står jeg på {aktor}", async function (this: AltinnWorld, aktor: Aktor) {
    await this.sider.meny.assertLoggedIn();
    await assertStarPa(this, aktor);
});

Then(
    "jeg står fortsatt på {aktor} når jeg går til hver av de andre flatene via menyen",
    async function (this: AltinnWorld, aktor: Aktor) {
        const start = this.navarendeFlate;
        if (!start) {
            throw new Error("Steget trenger å vite hvilken flate brukeren står på; logg inn via en flate først.");
        }

        for (const flate of FLATER.filter((f) => f !== start)) {
            await this.flater[flate].gaTilViaMenyen();
            await assertPaFlaten(this, flate);
            await assertStarPa(this, aktor);
            this.navarendeFlate = flate;
        }
    },
);

Then("er begge favorittene merket som favoritter i aktørvelgeren", async function (this: AltinnWorld) {
    const { favoritter } = await tilstand(this);
    for (const favoritt of favoritter) {
        await this.sider.aktorvelger.assertErFavoritt(favoritt);
    }
});

// Innboksens aktørfilter

When("jeg velger alle virksomheter i innboksens aktørfilter", async function (this: AltinnWorld) {
    await this.sider.arbeidsflate.velgAlleVirksomheterIAktorfilteret();
});

// Aktørvalget i appen

When("jeg starter bruksmønster-appen", async function (this: AltinnWorld) {
    await this.sider.app.navigateTo();
});

Then("spør appen hvem jeg vil sende inn for, og {aktor} er et av valgene", async function (this: AltinnWorld, aktor: Aktor) {
    await this.sider.app.assertKanSendeInnFor(aktor === "meg selv" ? this.user : await valgtVirksomhet(this, aktor));
});

// Aktører og favoritter i profilen

Given("jeg har satt en virksomhet som forhåndsvalgt aktør under Aktører og favoritter", async function (this: AltinnWorld) {
    const { arbeidsflateProfil, arbeidsflateAktorer } = this.sider;
    await husk(this);

    await arbeidsflateProfil.gaTilAktorer();
    await arbeidsflateAktorer.assertLoggedIn();
    const virksomhet = await arbeidsflateAktorer.forsteVirksomhetSomIkkeErFavoritt();
    this.log(`Forhåndsvalgt: ${virksomhet.navn} (${virksomhet.orgnr})`);

    await arbeidsflateAktorer.settSomForhandsvalgt(virksomhet);
    await arbeidsflateAktorer.assertErForhandsvalgt(virksomhet);
    (await tilstand(this)).valgte["den forhåndsvalgte virksomheten"] = virksomhet;
});

Given("jeg har lagt til to virksomheter som favoritter under Aktører og favoritter", async function (this: AltinnWorld) {
    const { arbeidsflateProfil, arbeidsflateAktorer } = this.sider;
    await husk(this);

    await arbeidsflateProfil.gaTilAktorer();
    await arbeidsflateAktorer.assertLoggedIn();

    const funnet = await tilstand(this);
    for (let i = 0; i < 2; i++) {
        const virksomhet = await arbeidsflateAktorer.forsteVirksomhetSomIkkeErFavoritt();
        this.log(`Favoritt: ${virksomhet.navn} (${virksomhet.orgnr})`);
        await arbeidsflateAktorer.leggTilFavoritt(virksomhet);
        await arbeidsflateAktorer.assertErFavoritt(virksomhet);
        funnet.favoritter.push(virksomhet);
    }
});

/**
 * Velger den første virksomheten i aktørvelgeren som brukeren ikke står på, en hovedenhet eller
 * en underenhet, og husker den som `aktor`.
 */
async function velgVirksomhet(world: AltinnWorld, aktor: "virksomheten" | "underenheten", underenhet: boolean) {
    const { aktorvelger } = world.sider;
    const virksomhet = await aktorvelger.forsteVirksomhet({ underenhet });
    world.log(`Velger ${virksomhet.navn} (${virksomhet.orgnr})`);
    await aktorvelger.velgVirksomhet(virksomhet);
    (await tilstand(world)).valgte[aktor] = virksomhet;
}

/**
 * Venter til `flate` har lastet, så headeren som sjekkes etterpå, er den nye flatens og ikke
 * den forrige. Menyen er klar når headeren er ferdig lastet. Infoportalen kjennes på adressen:
 * innloggingssjekken der leter etter navnet til brukeren, som ikke vises når hen står på en
 * virksomhet.
 */
async function assertPaFlaten(world: AltinnWorld, flate: Flate) {
    if (flate === "infoportalen") {
        await world.sider.infoportal.assertOnPage();
        await world.sider.meny.assertLoggedIn();
    } else {
        await world.flater[flate].assertInnlogget();
    }
}

async function assertStarPa(world: AltinnWorld, aktor: Aktor) {
    const { aktorvelger } = world.sider;
    if (aktor === "meg selv") {
        await aktorvelger.assertStarPa(world.user.name);
        return;
    }

    const { navn, orgnr } = await valgtVirksomhet(world, aktor);
    await aktorvelger.assertStarPa(navn, orgnr);
}

/** Virksomheten et tidligere steg har valgt som `aktor`. */
async function valgtVirksomhet(world: AltinnWorld, aktor: Exclude<Aktor, "meg selv">): Promise<Virksomhet> {
    const virksomhet = (await tilstand(world)).valgte[aktor];
    if (!virksomhet) {
        throw new Error(`Steget trenger ${aktor}; et tidligere steg må ha valgt den.`);
    }
    return virksomhet;
}
