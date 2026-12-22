import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";
import { REDIRECT_TIMEOUT } from "./navigasjon";

// Fra AccountSelector i @altinn/altinn-components.
const AKTORLISTE_OVERSKRIFT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Hvem vil du bruke Altinn på vegne av?",
    [Sprak.Nynorsk]: "Kven vil du bruke Altinn på vegner av?",
    [Sprak.Engelsk]: "Who do you want to use Altinn on behalf of?",
};

/**
 * Aktørvelgeren som åpner seg etter innlogging når brukeren kan representere flere
 * aktører. Etter mønster fra `selectActor` i access-management-frontend sine
 * Playwright-tester (playwright/pages/LoginPage.ts).
 */
export class AktorvelgerPom {
    readonly aktorliste: Locator;
    // Knappen i headeren med aktøren brukeren står på nå, ved siden av "Meny". Headeren kan
    // vises før brukeren har valgt språk, så menyknappen utelates på alle språk.
    readonly aktorKnapp: Locator;

    constructor(private page: Page, readonly sprak: Sprak) {
        // Rett etter innlogging er aktørlisten en egen side med overskriften som h1, ellers en dialog.
        const overskrift = page.getByRole("heading", { name: AKTORLISTE_OVERSKRIFT[sprak], exact: true });
        this.aktorliste = page.getByRole("dialog").or(page.getByRole("main").filter({ has: overskrift })).first();
        this.aktorKnapp = page
            .getByRole("banner")
            .getByRole("button")
            .filter({ hasNotText: /^(meny|menu)$/i })
            .first();
    }

    /**
     * Sørger for at brukeren står på `navn`, slik en bruker som ikke vet hvor mange aktører
     * hen har, ville gjort: har aktørlisten åpnet seg av seg selv etter innlogging, velges
     * `navn` der. Står brukeren allerede på `navn`, er det ingenting å velge; det gjelder også
     * når brukeren bare har seg selv, og lista ikke dukker opp. Ellers åpnes lista fra
     * headeren, og `navn` velges direkte. Har lista et søkefelt, søkes det på `navn` først.
     *
     * Prøves på nytt til brukeren står på `navn`. Rett etter innlogging kan lista åpne seg og
     * lukke seg igjen, og etter et språkbytte tegnes headeren på nytt, så et klikk kan bomme.
     */
    async velgAktorFraHeader(navn: string) {
        await expect(async () => {
            if (await this.aktorliste.isVisible()) {
                await this.sok(navn);
                await this.aktor(navn).click({ timeout: 2_000 });
            } else if (!(await this.starPa(navn))) {
                await this.aktorKnapp.click({ timeout: 2_000 });
                await this.sok(navn);
                await this.aktor(navn).click({ timeout: 2_000 });
            }
            await expect(this.aktorliste).toBeHidden({ timeout: 2_000 });
            await expect(this.aktorKnapp).toContainText(navn, { ignoreCase: true, timeout: 2_000 });
        }, `Står på ${navn}`).toPass({ timeout: 30_000 });
    }

    /**
     * Tilgangsstyring åpner aktørlisten etter innlogging når brukeren kan representere flere
     * enn seg selv, og menyen er låst til noe er valgt. Venter til siden har avgjort om lista
     * åpner seg, og velger `navn` der. Mangler `navn` i lista, som rett etter en ny fullmakt,
     * går det via {@link ventPaOgVelgAktorFraHeader}.
     */
    async velgAktorEtterInnlogging(navn: string) {
        const menyKlar = this.page
            .getByRole("banner")
            .getByRole("button", { name: /^(meny|menu)$/i })
            .and(this.page.locator(":enabled"));
        await expect(this.aktorliste.or(menyKlar).first(), "Aktørlisten eller menyen er klar")
            .toBeVisible({ timeout: REDIRECT_TIMEOUT });

        // Lista kan lukke seg igjen like etter at den har åpnet seg, og da blir menyen klar.
        if (await this.aktorliste.isVisible()) {
            await this.sok(navn);
            await expect(this.aktorer().or(menyKlar).first(), "Aktørlisten eller menyen er klar")
                .toBeVisible();
        }

        if (await this.aktor(navn).isVisible()) {
            await this.velgAktorFraHeader(navn);
            return;
        }

        // Står lista åpen uten `navn`, er fullmakten så ny at den ikke er med ennå. Ellers kan
        // brukeren stå på `navn` allerede. Det viser knappen i headeren, som kan tegnes en stund
        // etter menyen, særlig når Playwright tar opp en trace.
        if (!(await this.aktorliste.isVisible())) {
            await expect(this.aktorKnapp, "Knappen med aktøren i headeren er klar").toBeVisible();
            if (await this.starPa(navn)) {
                await this.velgAktorFraHeader(navn);
                return;
            }
        }
        await this.ventPaOgVelgAktorFraHeader(navn);
    }

    /**
     * Som {@link velgAktorFraHeader}, men venter til `navn` er med i lista. Rett etter
     * en ny fullmakt kan aktøren mangle, så siden lastes på nytt og lista åpnes igjen
     * til den er der. Lista kan
     * åpne seg av seg selv etter innlastingen, og da er knappen i headeren deaktivert.
     */
    async ventPaOgVelgAktorFraHeader(navn: string) {
        await expect(async () => {
            await this.page.reload();
            await expect(this.aktorliste.or(this.aktorKnapp).first()).toBeVisible();
            if (!(await this.aktorliste.isVisible())) {
                await this.aktorKnapp.click();
            }
            await this.sok(navn);
            await expect(this.aktor(navn)).toBeVisible({ timeout: 5_000 });
        }, `${navn} er med i aktørlisten`).toPass({ timeout: 60_000 });
        await this.velg(navn);
    }

    private async starPa(navn: string): Promise<boolean> {
        const tekst = await this.aktorKnapp.innerText({ timeout: 2_000 });
        return tekst.toLowerCase().includes(navn.toLowerCase());
    }

    /**
     * Navnet skrives med store bokstaver i lista, og menypunktet har med fødselsdato eller
     * org.nr, så det matches uten store og små bokstaver og uten å kreve hele navnet.
     */
    private aktor(navn: string): Locator {
        return this.aktorer({ name: new RegExp(escapeRegex(navn), "i") }).first();
    }

    /**
     * Aktørene i lista. Den gamle lista har dem som menypunkter, den nye (med Favoritter
     * øverst) som knapper i lister. Begge godtas til alle miljøene har den nye.
     */
    private aktorer(options?: { name: RegExp }): Locator {
        return this.aktorliste
            .getByRole("menuitem", options)
            .or(this.aktorliste.getByRole("listitem").getByRole("button", options));
    }

    // Lister med mange aktører har et søkefelt og tegner bare aktørene som er synlige, så en
    // aktør lenger ned finnes ikke på siden før det er søkt.
    private async sok(navn: string) {
        // Søkefeltet er et searchbox, eller et combobox når menyen styres med tastaturet.
        const sokefelt = this.aktorliste.getByRole("searchbox").or(this.aktorliste.getByRole("combobox")).first();
        if (await sokefelt.isVisible()) {
            await sokefelt.fill(navn);
        }
    }

    private async velg(navn: string) {
        await this.aktor(navn).click();
        await expect(this.aktorliste, "Aktørlisten lukkes etter valget").toBeHidden();
        await expect(this.aktorKnapp, `Står på ${navn}`).toContainText(navn, { ignoreCase: true });
    }
}
