import "felles/config/dotenv";

import { After, AfterAll, Before, BeforeAll, setDefaultTimeout, setWorldConstructor, Status, World } from "@cucumber/cucumber";
import { TestUser } from "felles/config/environment";
import { miljoer, MiljoNavn } from "felles/config/miljoer";
import { Browser, BrowserContext, nyKontekst, Page, startChrome } from "felles/config/nettlesere";
import { Sprak } from "felles/config/sprak";
import { Testbrukere } from "felles/helpers/testbrukere";
import { lagSider, SideOppsett, Sider } from "felles/pages/sider";
import { lukkDialogOmRolleutfasing } from "felles/pages/tilgangsstyring/forside";
import { rmSync } from "fs";
import path from "path";

import { Flate } from "./flater";

// Cucumbers standard er fem sekunder per steg, og en innlogging via ID-porten eller en
// runde innom alle flatene tar lengre tid enn det. Playwright-testene har 60 sekunder.
setDefaultTimeout(60_000);

// Reservasjonene til testbrukerne, slik Playwright har dem i output-mappa si. De slettes
// ved start, så de gjelder én kjøring.
const RESERVASJONER = path.join(__dirname, "..", "..", "test-results", ".testbrukere");

// Egne testbrukere i at23 og tt02, så scenariene aldri bruker de samme som Playwright-testene,
// som kan kjøre samtidig. Prod har ingen egne, og bruker listene i felles.
const TESTDATA = path.join(__dirname, "..", "..", "testdata");

// Bare Chrome og bokmål inntil videre, som i Playwright-testene.
export const SPRAK = Sprak.Bokmaal;

type Miljo = SideOppsett & { navn: MiljoNavn };

/** Miljøet profilen har valgt, fra de samme miljøene som Playwright-testene kjører mot. */
function lesMiljo(navn: unknown): Miljo {
    if (typeof navn !== "string" || !navn) {
        throw new Error("Velg miljø med en profil, for eksempel npm run test:at23.");
    }
    if (!(navn in miljoer)) {
        throw new Error(`Ukjent miljø ${navn}; miljøene står i felles/config/miljoer.ts.`);
    }

    const { urler, mockporten, testAppConfig } = miljoer[navn as MiljoNavn];
    return { navn: navn as MiljoNavn, urler, mockporten, testAppConfig: testAppConfig(SPRAK), sprak: SPRAK };
}

/** Det stegene kan gjøre med en flate. */
export type FlateSteg = {
    loggInn(): Promise<void>;
    gaTilViaMenyen(): Promise<void>;
    gaTilDirekte(): Promise<void>;
    assertInnlogget(): Promise<void>;
    assertUtlogget(): Promise<void>;
};

/**
 * Ett scenario: en egen nettleserkontekst, en egen testbruker og page objectene fra
 * Playwright-testene.
 */
export class AltinnWorld extends World<{ miljo?: string }> {
    context!: BrowserContext;
    page!: Page;
    user!: TestUser;
    // For steg som trenger flere brukere eller en fra en annen gruppe enn `user`.
    testbrukere!: Testbrukere;
    sider!: Sider;
    flater!: Record<Flate, FlateSteg>;

    // Flaten brukeren står på, så stegene vet hvilke som er "de andre".
    navarendeFlate?: Flate;

    // Fanen en lenke åpnet, for steget som sjekker den. Den lukkes med konteksten.
    nyFane?: Page;

    // Øktene fra nySesjon. De lukkes når scenariet er ferdig.
    sesjoner: Page[] = [];

    /** En egen nettleserøkt for en bruker til, som `nySesjon` i Playwright-testene. */
    async nySesjon(): Promise<Sider & { page: Page }> {
        const page = await (await nyKontekst(browser)).newPage();
        this.sesjoner.push(page);
        return { page, ...lagSider(page, miljo) };
    }

    async start(miljo: Miljo, testId: string, gruppe: string) {
        this.context = await nyKontekst(browser);
        this.page = await this.context.newPage();
        await lukkDialogOmRolleutfasing(this.page);

        this.testbrukere = new Testbrukere(
            miljo.navn,
            path.join(RESERVASJONER, miljo.navn),
            testId,
            miljo.navn === "prod" ? undefined : TESTDATA,
        );
        [this.user] = this.testbrukere.reserver(gruppe, 1);
        this.log(`Testbruker: ${this.user.name}`);

        const { user } = this;
        const sider = lagSider(this.page, miljo);
        const { innlogging, meny } = sider;

        this.sider = sider;
        this.flater = {
            arbeidsflaten: {
                // Innboksen sender en utlogget bruker til innlogging og tilbake, som profilen.
                loggInn: () => innlogging.loggInnFraDyplenke(sider.arbeidsflate.url, user),
                gaTilViaMenyen: () => meny.gaTilInnboks(),
                gaTilDirekte: () => sider.arbeidsflate.navigateTo(),
                assertInnlogget: () => sider.arbeidsflate.assertLoggedIn(),
                assertUtlogget: () => sider.arbeidsflate.assertLoggedOut(user),
            },
            profilen: {
                // Profilen har ingen egen innloggingsknapp, så den nås med en lenke, som fra et varsel.
                loggInn: () => innlogging.loggInnFraDyplenke(sider.arbeidsflateProfil.url, user),
                gaTilViaMenyen: () => meny.gaTilProfil(),
                gaTilDirekte: () => sider.arbeidsflateProfil.navigateTo(),
                assertInnlogget: () => sider.arbeidsflateProfil.assertLoggedIn(),
                assertUtlogget: () => sider.arbeidsflateProfil.assertLoggedOut(user),
            },
            tilgangsstyring: {
                loggInn: () => innlogging.loggInnViaTilgangsstyring(user),
                gaTilViaMenyen: () => meny.gaTilTilgangsstyring(),
                gaTilDirekte: () => sider.tilgangsstyring.navigateTo(),
                assertInnlogget: () => sider.tilgangsstyring.assertLoggedIn(),
                assertUtlogget: () => sider.tilgangsstyring.assertLoggedOut(user),
            },
            infoportalen: {
                // "Logg inn" i headeren lander i innboksen, ikke i infoportalen.
                loggInn: () => innlogging.loggInnViaArbeidsflate(user),
                // "Altinn"-logoen i headeren går til infoportalens forside på alle flatene.
                gaTilViaMenyen: () => meny.gaTilForsiden(),
                gaTilDirekte: () => sider.infoportal.navigateTo(),
                assertInnlogget: () => sider.infoportal.assertLoggedIn(user),
                assertUtlogget: () => sider.infoportal.assertLoggedOut(user),
            },
        };
    }
}

setWorldConstructor(AltinnWorld);

let miljo: Miljo;
let browser: Browser;

BeforeAll(async function () {
    miljo = lesMiljo(this.parameters.miljo);
    rmSync(RESERVASJONER, { recursive: true, force: true });
    browser = await startChrome();
});

AfterAll(async function () {
    await browser?.close();
});

// Testbrukeren er en privatperson uten virksomhet, eller med taggen @dagligLeder en daglig
// leder, som kan representere virksomhetene sine.
Before(async function (this: AltinnWorld, { testCaseStartedId, pickle }) {
    const dagligLeder = pickle.tags.some(({ name }) => name === "@dagligLeder");
    await this.start(miljo, testCaseStartedId, dagligLeder ? "dagligLeder" : "privatPersonUtenVirksomhet");
});

After(async function (this: AltinnWorld, { result }) {
    if (result?.status === Status.FAILED && this.page) {
        this.attach(await this.page.screenshot({ fullPage: true }), "image/png");
    }
    await this.context?.close();
    for (const page of this.sesjoner) {
        if (result?.status === Status.FAILED) {
            this.attach(await page.screenshot({ fullPage: true }), "image/png");
        }
        await page.context().close();
    }
});
