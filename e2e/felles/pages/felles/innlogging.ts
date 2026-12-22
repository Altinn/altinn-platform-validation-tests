import { Locator, Page } from "@playwright/test";

import { requireEnv, TestUser, Urler } from "../../config/environment";
import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { InfoportalForsidePom } from "../infoportal/forside";
import { tilgangsstyringUrl } from "../tilgangsstyring/forside";
import { AktorvelgerPom } from "./aktorvelger";
import { MenyPom } from "./meny";
import { REDIRECT_TIMEOUT } from "./navigasjon";

/**
 * Cookiene sesjonen faktisk ligger i. `AltinnStudioRuntime` er Altinn-tokenet og
 * `altinnsession` sesjonen bak det. Verifisert i at23, tt02 og prod: de to er
 * nøyaktig de som forsvinner ved utlogging.
 */
const SESJONSCOOKIES = ["AltinnStudioRuntime", "altinnsession"];

/** Nivået TestID logger inn på i ID-porten: betydelig er nivå 3 og høyt nivå 4. */
export type TestIdNiva = "betydelig" | "hoyt";

// Engangskoden selvidentifiserte brukere får, er alltid denne i testmiljøene.
const ENGANGSKODE = "12345";

/**
 * Innloggingen går via en av de to hovedsidene, arbeidsflaten eller tilgangsstyring.
 * Om den går via ID-porten med TestID eller via Mockporten styres av `mockporten` i
 * projectet, siden TestID ikke finnes i prod.
 *
 * Språket er ikke valgt ennå ved innlogging, så tekstene her matches på alle språk.
 */
export class InnloggingPom {
    private readonly meny: MenyPom;
    // Innloggingen via arbeidsflaten starter på infoportalens "Logg inn"-knapp.
    private readonly infoportal: InfoportalForsidePom;
    private readonly aktorvelger: AktorvelgerPom;

    // Mockporten
    readonly passwordField: Locator;
    readonly mockportenPidField: Locator;
    readonly testUserLoginButton: Locator;

    // ID-porten med TestID
    readonly testIdHoytNivaaLink: Locator;
    readonly testIdBetydeligNivaaLink: Locator;
    readonly idportenPidField: Locator;
    readonly submitButton: Locator;

    // Selvidentifisert bruker: e-post og engangskode i MinID SI, fra International i ID-porten.
    // ID-porten og MinID SI viser bokmål også når nettleseren ber om engelsk.
    readonly internationalButton: Locator;
    readonly epostLoginLink: Locator;
    readonly epostField: Locator;
    readonly nesteButton: Locator;
    readonly engangskodeField: Locator;
    readonly bekreftButton: Locator;

    // Forankret, så et framtidig "Logg ut av alle enheter" ikke treffes.
    readonly logoutButton: Locator;

    constructor(
        private page: Page,
        private urler: Urler,
        private mockporten: boolean,
        sprak: Sprak,
    ) {
        this.meny = new MenyPom(page);
        this.infoportal = new InfoportalForsidePom(page, urler.infoportal, sprak);
        this.aktorvelger = new AktorvelgerPom(page, sprak);

        this.passwordField = page.getByLabel(/shared access password/i);
        this.mockportenPidField = page.getByLabel(/fødselsnummer/i);
        this.testUserLoginButton = page.getByRole("button", {
            name: /log in as test user/i,
        });

        // Med denne får du nivå 4-innlogging
        this.testIdHoytNivaaLink = page.getByRole("link", { name: /TestID på nivå høyt/i });
        // og med denne nivå 3. Den heter "TestID Lag din egen testbruker", og den på nivå høyt har
        // "på nivå høyt" etter "TestID".
        this.testIdBetydeligNivaaLink = page.getByRole("link", { name: /^TestID Lag din egen/i });
        this.idportenPidField = page.locator("input[name=\"pid\"]");
        this.submitButton = page.locator("#submit");

        // Navnet er " International", med et ikon foran.
        this.internationalButton = page.getByRole("button", { name: "International" });
        this.epostLoginLink = page.getByRole("link", { name: /^Email login/ });
        this.epostField = page.getByRole("textbox", { name: "E-postadresse" });
        this.nesteButton = page.getByRole("button", { name: "Neste" });
        this.engangskodeField = page.getByRole("textbox", { name: "Engangskode" });
        this.bekreftButton = page.getByRole("button", { name: "Bekreft" });

        this.logoutButton = page
            .getByRole("button", { name: /^(logg ut|log out)$/i })
            .first();
    }

    /**
     * Logger inn fra infoportalens "Logg inn"-knapp, som lander på arbeidsflaten.
     * Med Mockporten er det `goto` som bestemmer flaten.
     */
    async loggInnViaArbeidsflate(user: TestUser) {
        if (this.mockporten) {
            await this.loggInnMedMockporten(this.urler.arbeidsflate, user);
            return;
        }

        await this.page.goto(this.urler.infoportal);
        await this.infoportal.loginButton.click();
        await this.loggInnMedTestId(user);
    }

    /**
     * Logger inn fra Tilgangsstyring i infoportalens meny, som lander på
     * tilgangsstyring. Med Mockporten er det `goto` som bestemmer flaten.
     *
     * Tilgangsstyring legger selv på `openAccountMenu=true` når den sender brukeren til
     * innlogging, og det er den som åpner aktørvelgeren etterpå. Mockporten-flyten går
     * forbi det, så parameteren legges på her. Etter innloggingen velges `aktor`, som er
     * brukeren selv hvis ikke noe annet er gitt, så menyen ikke står låst.
     */
    async loggInnViaTilgangsstyring(user: TestUser, aktor = user.name) {
        if (this.mockporten) {
            await this.loggInnMedMockporten(`${tilgangsstyringUrl(this.urler.tilgangsstyring)}?openAccountMenu=true`, user);
        } else {
            await this.page.goto(this.urler.infoportal);
            await this.meny.gaTilTilgangsstyring();
            await this.loggInnMedTestId(user);
        }

        await this.aktorvelger.velgAktorEtterInnlogging(aktor);
    }

    /**
     * Logger inn fra en direkte lenke, slik en bruker som kommer fra et varsel eller et
     * bokmerke gjør: siden sender brukeren til innlogging og tilbake etterpå. TestID logger
     * inn på `niva`; Mockporten har ikke noe valg av nivå.
     */
    async loggInnFraDyplenke(url: string, user: TestUser, niva: TestIdNiva = "hoyt") {
        if (this.mockporten) {
            await this.loggInnMedMockporten(url, user);
            return;
        }

        await this.page.goto(url);
        await this.loggInnMedTestId(user, niva);
    }

    /**
     * Fortsetter fra ID-portens valg av innloggingsmetode, med TestID på `niva`. Sjekker at
     * valget er der først, så en redirect som ikke kommer fram feiler her og ikke på klikket.
     */
    async loggInnMedTestId(user: TestUser, niva: TestIdNiva = "hoyt") {
        const testId = niva === "hoyt" ? this.testIdHoytNivaaLink : this.testIdBetydeligNivaaLink;

        await expect(testId, "Er på ID-porten").toBeVisible({
            timeout: REDIRECT_TIMEOUT,
        });
        await testId.click();
        await this.idportenPidField.fill(user.pid);
        await this.submitButton.click();
    }

    /**
     * Logger inn som selvidentifisert bruker, med e-post og engangskode i stedet for
     * fødselsnummer, fra en lenke som sender brukeren til innlogging. Første innlogging med
     * en adresse oppretter brukeren. Innloggingen er på nivå 0.
     */
    async loggInnSomSelvidentifisert(url: string, epost: string) {
        if (this.mockporten) {
            throw new Error("Mockporten har ikke selvidentifiserte brukere; de logger inn via ID-porten.");
        }

        await this.page.goto(url);
        await expect(this.internationalButton, "Er på ID-porten").toBeVisible({
            timeout: REDIRECT_TIMEOUT,
        });
        await this.internationalButton.click();
        await this.epostLoginLink.click();
        await this.epostField.fill(epost);
        await this.nesteButton.click();
        await this.engangskodeField.fill(ENGANGSKODE);
        await this.bekreftButton.click();
    }

    /**
     * Flyten må starte på Altinns login-endepunkt, siden `state` opprettes
     * serverside; en authorize-URL kan ikke bygges her eller gjenbrukes.
     */
    private async loggInnMedMockporten(goto: string, user: TestUser) {
        await this.page.goto(
            `${this.urler.platform}/authentication/api/v1/authentication?goto=${encodeURIComponent(goto)}&iss=mockporten`,
        );

        // Tjenesten låser seg globalt etter fem feilforsøk, så testen skal feile
        // på et manglende passord framfor å prøve seg fram.
        await expect(this.mockportenPidField, "Er på Mockporten").toBeVisible();
        await this.passwordField.fill(requireEnv("TEST_IDP_PASSWORD"));
        await this.mockportenPidField.fill(user.pid);
        await this.testUserLoginButton.click();
    }

    /**
     * Logger ut og venter til sesjonscookiene er borte. En flate som er nede ser
     * utlogget ut uansett, mens en cookie som ligger igjen betyr at `/logout` ikke
     * gjorde jobben sin. Cookiene ryddes først når kjeden via ID-porten og tilbake
     * til `/logout/handleloggedout` er ferdig, så ventingen hører til utloggingen.
     */
    async loggUt() {
        await this.meny.clickMenuButton();

        await expect(this.logoutButton, "Logg ut ligger i menyen").toBeEnabled();
        await this.logoutButton.click();

        await expect
            .poll(
                async () =>
                    (await this.page.context().cookies())
                        .filter(
                            (cookie) =>
                                SESJONSCOOKIES.includes(cookie.name) && cookie.value !== "",
                        )
                        .map((cookie) => cookie.name),
                {
                    message: "Sesjonscookiene er borte etter utlogging",
                    timeout: REDIRECT_TIMEOUT,
                },
            )
            .toEqual([]);

        // Cookiene er borte før ID-porten har sendt brukeren videre til infoportalen, og en
        // navigering før det avbrytes av den redirecten.
        await this.page.waitForURL(`${this.urler.infoportal}/**`, { timeout: REDIRECT_TIMEOUT });
    }
}
