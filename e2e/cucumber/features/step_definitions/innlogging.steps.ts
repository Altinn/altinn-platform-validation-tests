import { Given, Then, When } from "@cucumber/cucumber";
import { expect } from "felles/helpers/expect";

import { Flate, FLATER } from "../support/flater";
import { assertPaSkjemaoversikten, Lenke, skjemaoversikt } from "../support/lenker";
import { AltinnWorld } from "../support/world";

Given("at jeg ikke er logget inn", async function (this: AltinnWorld) {
    // Hvert scenario har sin egen nettleserkontekst, så dette sjekker at ingenting er arvet.
    expect(await this.context.cookies(), "Nettleseren har ingen cookies").toEqual([]);
});

When("jeg logger inn via {flate}", async function (this: AltinnWorld, flate: Flate) {
    await this.flater[flate].loggInn();
    this.navarendeFlate = flate;
});

Given("at jeg er innlogget på {flate}", async function (this: AltinnWorld, flate: Flate) {
    await this.flater[flate].loggInn();
    await this.flater[flate].assertInnlogget();
    this.navarendeFlate = flate;
});

// Flaten som sjekkes, er den brukeren står på. Innloggingen via infoportalen lander på
// arbeidsflaten, så det er her "de andre flatene" får sitt utgangspunkt.
Then("er jeg innlogget på {flate}", async function (this: AltinnWorld, flate: Flate) {
    await this.flater[flate].assertInnlogget();
    this.navarendeFlate = flate;
});

Then("er jeg fortsatt innlogget på {flate}", async function (this: AltinnWorld, flate: Flate) {
    await this.flater[flate].assertInnlogget();
});

When("jeg laster siden på nytt", async function (this: AltinnWorld) {
    await this.page.reload();
});

Then("jeg er fortsatt innlogget når jeg går til de andre flatene via menyen", async function (this: AltinnWorld) {
    await gaTilDeAndreFlatene(this, false);
});

Then(
    "jeg er fortsatt innlogget når jeg går til hver av de andre flatene via menyen og laster den på nytt",
    async function (this: AltinnWorld) {
        await gaTilDeAndreFlatene(this, true);
    },
);

Then("jeg er fortsatt innlogget når jeg går til Alle skjema og tjenester via menyen", async function (this: AltinnWorld) {
    await this.sider.meny.gaTilSkjemaoversikt();
    await assertPaSkjemaoversikten(this);
    await skjemaoversikt(this).assertLoggedIn(this.user);
});

When("jeg logger ut", async function (this: AltinnWorld) {
    // Venter selv til sesjonscookiene er borte, så en utlogging som ikke virket, feiler her.
    await this.sider.innlogging.loggUt();
});

// Infoportalen sjekkes, men logges ikke ut fra: den har ikke menyen utloggingen ligger i.
Then("er jeg utlogget på alle flatene", async function (this: AltinnWorld) {
    for (const flate of FLATER) {
        await this.flater[flate].gaTilDirekte();
        await this.flater[flate].assertUtlogget();
    }
});

// En lenke fra et bokmerke eller et gammelt varsel.
Then("er jeg ikke innlogget når jeg går rett til {lenke}", async function (this: AltinnWorld, lenke: Lenke) {
    await this.page.goto(lenke.url(this), { waitUntil: "commit" });
    await lenke.assertIkkeInnlogget(this);
});

/**
 * Går via menyen fra flaten brukeren står på til hver av de andre, i rekkefølgen i
 * `FLATER`, og sjekker at brukeren er innlogget på hver av dem.
 */
async function gaTilDeAndreFlatene(world: AltinnWorld, lastPaNytt: boolean) {
    const start = world.navarendeFlate;
    if (!start) {
        throw new Error("Steget trenger å vite hvilken flate brukeren står på; logg inn via en flate først.");
    }

    for (const flate of FLATER.filter((f) => f !== start)) {
        await world.flater[flate].gaTilViaMenyen();
        await world.flater[flate].assertInnlogget();

        if (lastPaNytt) {
            await world.page.reload();
            await world.flater[flate].assertInnlogget();
        }

        world.navarendeFlate = flate;
    }
}
