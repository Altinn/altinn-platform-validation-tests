import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex, orgnrRegex } from "../../helpers/regex";
import { tilgjengeligNavn, Virksomhet } from "../arbeidsflate/aktorer";
import { REDIRECT_TIMEOUT } from "./navigasjon";

// Fra AccountSelector i @altinn/altinn-components.
const AKTORLISTE_OVERSKRIFT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Hvem vil du bruke Altinn på vegne av?",
    [Sprak.Nynorsk]: "Kven vil du bruke Altinn på vegner av?",
    [Sprak.Engelsk]: "Who do you want to use Altinn on behalf of?",
};
// Fra useAccountSelector i @altinn/altinn-components: account_favorites og remove_from_favorites.
// Hjerteknappen heter "<teksten>: <navnet på aktøren>".
const FAVORITTER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Favoritter",
    [Sprak.Nynorsk]: "Favorittar",
    [Sprak.Engelsk]: "Favorites",
};
const FJERN_FRA_FAVORITTER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Fjern fra favoritter",
    [Sprak.Nynorsk]: "Fjern frå favorittar",
    [Sprak.Engelsk]: "Remove from favorites",
};

// Underenhetene har "↳" foran org.nr. i lista, på alle språk.
const UNDERENHET = "↳";
const ORGNR = orgnrRegex();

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

    /** Åpner aktørlisten fra headeren, hvis den ikke er åpen allerede. */
    async apneAktorliste() {
        await expect(async () => {
            if (!(await this.aktorliste.isVisible())) {
                await this.aktorKnapp.click({ timeout: 2_000 });
            }
            await expect(this.aktorliste).toBeVisible({ timeout: 2_000 });
        }, "Aktørlisten er åpen").toPass({ timeout: 30_000 });
    }

    /**
     * Den første virksomheten i aktørlisten som brukeren ikke står på, en hovedenhet eller med
     * `underenhet` en underenhet. Lista lukkes etterpå.
     */
    async forsteVirksomhet({ underenhet = false }: { underenhet?: boolean } = {}): Promise<Virksomhet> {
        // Headeren viser org.nr. når brukeren står på en virksomhet.
        const navarende = (await this.aktorKnapp.innerText()).match(ORGNR)?.[0];
        await this.apneAktorliste();
        // Innboksen husker søket fra forrige gang lista var åpen.
        await this.sok("");

        const virksomheter = this.aktorer().filter({ hasText: ORGNR });
        let kandidater = underenhet
            ? virksomheter.filter({ hasText: UNDERENHET })
            : virksomheter.filter({ hasNotText: UNDERENHET });
        if (navarende) {
            kandidater = kandidater.filter({ hasNotText: orgnrRegex(navarende) });
        }
        const knapp = kandidater.first();
        await this.blaTil(knapp, `Aktørlisten har en ${underenhet ? "underenhet" : "hovedenhet"}`);

        const tekst = await knapp.innerText();
        const orgnr = tekst.match(ORGNR)?.[0].replace(/\D/g, "");
        if (!orgnr) {
            throw new Error(`Fant ikke org.nr. i aktørlisten: "${tekst}"`);
        }

        // Lista kan tegnes på nytt etter at det er bladd i den, så `knapp` er en annen rad neste
        // gang den leses. Navnet leses derfor fra raden med org.nr., som søkes opp.
        await this.sok(orgnr);
        const navn = await tilgjengeligNavn(this.aktorer().filter({ hasText: orgnrRegex(orgnr) }).first());
        if (!navn) {
            throw new Error(`Fant ikke navnet til ${orgnr} i aktørlisten.`);
        }

        await this.page.keyboard.press("Escape");
        await expect(this.aktorliste, "Aktørlisten lukker seg").toBeHidden();
        return { orgnr, navn };
    }

    /**
     * Velger virksomheten i aktørlisten i headeren. Den søkes opp og finnes på org.nr., siden en
     * underenhet har samme navn som hovedenheten. Prøves på nytt som {@link velgAktorFraHeader}.
     */
    async velgVirksomhet({ orgnr, navn }: Virksomhet) {
        await expect(async () => {
            if (!(await this.aktorliste.isVisible())) {
                await this.aktorKnapp.click({ timeout: 2_000 });
            }
            await this.sok(orgnr);
            await this.aktorer().filter({ hasText: orgnrRegex(orgnr) }).first().click({ timeout: 2_000 });
            await expect(this.aktorliste).toBeHidden({ timeout: 2_000 });
            await expect(this.aktorKnapp).toContainText(orgnrRegex(orgnr), { timeout: 2_000 });
        }, `Står på ${navn} (${orgnr})`).toPass({ timeout: 30_000 });
    }

    /**
     * Headeren viser at brukeren står på `navn`, og for en virksomhet på `orgnr`, siden en
     * underenhet har samme navn som hovedenheten.
     */
    async assertStarPa(navn: string, orgnr?: string) {
        await expect(this.aktorKnapp, `Headeren viser ${navn}`).toContainText(navn, { ignoreCase: true });
        if (orgnr) {
            await expect(this.aktorKnapp, `Headeren viser org.nr. ${orgnr}`).toContainText(orgnrRegex(orgnr));
        }
    }

    /** Den åpne aktørlisten har virksomheten under Favoritter, med hjerteknappen som fjerner den derfra. */
    async assertErFavoritt({ orgnr, navn }: Virksomhet) {
        const favoritt = this.aktorliste
            .getByRole("list", { name: FAVORITTER[this.sprak], exact: true })
            .getByRole("listitem")
            .filter({ hasText: orgnrRegex(orgnr) });
        await expect(favoritt, `${navn} står under favorittene`).toBeVisible();
        await expect(
            favoritt.getByRole("button", { name: `${FJERN_FRA_FAVORITTER[this.sprak]}: ${navn}`, exact: true }),
            `${navn} er merket som favoritt`,
        ).toBeVisible();
    }

    /**
     * Blar nedover i aktørlisten til `aktor` er tegnet. Lange lister tegner bare radene rundt det
     * som vises, og personene står før virksomhetene, så en virksomhet kan ligge langt nede. Det
     * rulles med musehjulet over den siste raden som er tegnet, så lista tegner de neste.
     */
    private async blaTil(aktor: Locator, melding: string) {
        await expect(async () => {
            if (!(await aktor.isVisible())) {
                await this.aktorer().last().hover({ timeout: 2_000 });
                await this.page.mouse.wheel(0, 400);
            }
            await expect(aktor).toBeVisible({ timeout: 1_000 });
        }, melding).toPass({ timeout: 30_000 });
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
    // Søket treffer navnet og org.nr. uten mellomrom.
    private async sok(tekst: string) {
        // Søkefeltet er et searchbox, eller et combobox når menyen styres med tastaturet.
        const sokefelt = this.aktorliste.getByRole("searchbox").or(this.aktorliste.getByRole("combobox")).first();
        if (await sokefelt.isVisible()) {
            await sokefelt.fill(tekst);
        }
    }

    private async velg(navn: string) {
        await this.aktor(navn).click();
        await expect(this.aktorliste, "Aktørlisten lukkes etter valget").toBeHidden();
        await expect(this.aktorKnapp, `Står på ${navn}`).toContainText(navn, { ignoreCase: true });
    }
}
