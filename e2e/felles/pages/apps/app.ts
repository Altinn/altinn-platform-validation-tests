import { Locator, Page } from "@playwright/test";

import { TestAppConfig, TestUser } from "../../config/environment";
import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";
import { Virksomhet } from "../arbeidsflate/aktorer";
import { REDIRECT_TIMEOUT } from "../felles/navigasjon";

// Appen legger instansen i urlen: #/instance/{partyId}/{instanceGuid}/...
const INSTANS = "/instance/";

export type Instans = { partyId: string; guid: string };

// Tekstene er fra app-frontend-react (src/language/texts), og tjenesteeieren fra altinn-orgs.json.
const TILBAKE_TIL_INNBOKS: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Tilbake til innboks",
    [Sprak.Nynorsk]: "Tilbake til innboks",
    [Sprak.Engelsk]: "Back to inbox",
};
const FOR: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "for",
    [Sprak.Nynorsk]: "for",
    [Sprak.Engelsk]: "for",
};
const TTD: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Testdepartementet",
    [Sprak.Nynorsk]: "Testdepartementet",
    [Sprak.Engelsk]: "Test Ministry",
};
const NESTE: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Neste",
    [Sprak.Nynorsk]: "Neste",
    [Sprak.Engelsk]: "Next",
};
// Fra tekstene til brukermonster-test-app. Appen har foreløpig bare bokmålsteksten, så
// nynorsk og engelsk må legges inn i appen før de språkene skrus på, se #694.
const SEND_INN: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Send inn",
    [Sprak.Nynorsk]: "Send inn",
    [Sprak.Engelsk]: "Submit",
};

// Personoppslaget (PersonLookup) i app-frontend-react.
const PERSONOPPSLAG: Record<Sprak, { fodselsnummer: string; etternavn: string; hent: string; fjern: string }> = {
    [Sprak.Bokmaal]: { fodselsnummer: "Fødselsnummer", etternavn: "Etternavn", hent: "Hent opplysninger", fjern: "Fjern" },
    [Sprak.Nynorsk]: { fodselsnummer: "Fødselsnummer", etternavn: "Etternamn", hent: "Hent opplysningar", fjern: "Fjern" },
    [Sprak.Engelsk]: { fodselsnummer: "National ID number/D-number", etternavn: "Surname", hent: "Fetch details", fjern: "Clear" },
};

// Appen står på kvitteringen når prosessen er ferdig: #/instance/{partyId}/{instanceGuid}/ProcessEnd
const KVITTERING = "/ProcessEnd";

// Ellers står appen på en side i en oppgave: #/instance/{partyId}/{instanceGuid}/{oppgave}/{side}
const SIDE = /\/instance\/[^/]+\/[^/]+\/([^/?]+\/[^/?]+)/;

// Aktørvalget i app-frontend-react (party_selection.header og unit_personal_number), som appen
// viser når brukeren kan representere flere enn seg selv.
const HVEM_SENDE_INN_FOR: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Hvem vil du sende inn for?",
    [Sprak.Nynorsk]: "Kven vil du sende inn for?",
    [Sprak.Engelsk]: "Who do you want to represent?",
};
const PERSONNUMMER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "personnr.",
    [Sprak.Nynorsk]: "personnr.",
    [Sprak.Engelsk]: "pers. number",
};
const SOK_ETTER_AKTOR: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Søk etter aktør",
    [Sprak.Nynorsk]: "Søk etter aktør",
    [Sprak.Engelsk]: "Search for a party",
};

// Appen viser det forkortede navnet fra Folkeregisteret, maks 25 tegn: det kan være snudd,
// forkortet eller kuttet («U. SILHUETT FLØYTE», «KØ KJÆRLIG», «TESTFORNAVN 17583 TESTETT»).
// Fornavnet eller etternavnet står helt, så det holder at ett av dem matcher.
function navnIAppen(bruker: TestUser): string {
    const navn = [bruker.firstName, bruker.lastName].map(escapeRegex);
    return `(?:${navn.join("|")})`;
}

/**
 * En app fra ttd, for eksempel brukermonster-test-app. `appsUrl` er `urler.apps`.
 */
export class AppPom {
    readonly presentationHeading: Locator;
    readonly hovedinnhold: Locator;
    readonly tilbakeTilInnboksLink: Locator;
    readonly nesteButton: Locator;
    readonly sendInnButton: Locator;
    readonly header: Locator;
    readonly id: string;
    readonly url: string;
    readonly tjenesteeier: string;
    readonly visningsnavn: string;

    constructor(
        private page: Page,
        appsUrl: string,
        testAppConfig: Pick<TestAppConfig, "id" | "visningsnavn">,
        private sprak: Sprak,
    ) {
        this.visningsnavn = testAppConfig.visningsnavn;
        this.id = testAppConfig.id;
        this.url = `${appsUrl}/${this.id}/`;
        this.tjenesteeier = TTD[sprak];
        this.presentationHeading = page.getByTestId("presentation-heading");
        this.hovedinnhold = page.locator("#main-content");
        this.header = page.getByRole("banner");
        this.tilbakeTilInnboksLink = page.getByRole("link", { name: TILBAKE_TIL_INNBOKS[sprak], exact: true });
        this.nesteButton = this.hovedinnhold.getByRole("button", { name: NESTE[sprak], exact: true });
        this.sendInnButton = this.hovedinnhold.getByRole("button", { name: SEND_INN[sprak], exact: true });
    }

    async navigateTo() {
        await this.page.goto(this.url);
    }

    async gaTilInstans({ partyId, guid }: Instans) {
        await this.page.goto(`${this.url}#${INSTANS}${partyId}/${guid}`);
    }

    async gaTilbakeTilInnboks() {
        await this.tilbakeTilInnboksLink.click();
    }

    async gaTilNesteSide() {
        await this.nesteButton.click();
    }

    /**
     * Slår opp `bruker` i personoppslaget, som er obligatorisk. Appen slår opp i Altinn
     * Register, og "Fjern" vises først når oppslaget har funnet personen.
     */
    async fyllUtPersonoppslag(bruker: TestUser) {
        const tekster = PERSONOPPSLAG[this.sprak];
        await this.hovedinnhold.getByRole("textbox", { name: tekster.fodselsnummer, exact: true }).fill(bruker.pid);
        await this.hovedinnhold.getByRole("textbox", { name: tekster.etternavn, exact: true }).fill(bruker.lastName);
        await this.hovedinnhold.getByRole("button", { name: tekster.hent, exact: true }).click();
        await expect(
            this.hovedinnhold.getByRole("button", { name: tekster.fjern, exact: true }),
            `Personoppslaget fant ${bruker.name}`,
        ).toBeVisible();
    }

    /** Sender inn fra siste side, og appen går videre til kvitteringen. */
    async sendInn() {
        await this.sendInnButton.click();
    }

    /**
     * Appen viser kvitteringen for `instans`. Referansenummeret på kvitteringen er siste ledd
     * av guid-en, og det er det samme på alle språk.
     */
    async assertKvittering({ partyId, guid }: Instans) {
        await expect(this.page, "Appen står på kvitteringen").toHaveURL(
            (url) => url.href.includes(`${INSTANS}${partyId}/${guid}${KVITTERING}`),
        );
        await expect(this.hovedinnhold, "Kvitteringen viser referansenummeret").toContainText(guid.split("-").at(-1)!);
    }

    /** Instansen appen står på nå, lest fra urlen. */
    aktivInstans(): Instans {
        const [partyId, guid] = this.page.url().split(INSTANS)[1]?.split("/") ?? [];
        if (!partyId || !guid) {
            throw new Error(`Appen står ikke på en instans: ${this.page.url()}`);
        }
        return { partyId, guid };
    }

    /** Appen viser `instans`, og ikke for eksempel en feilside eller aktørvalget. */
    async assertViserInstans({ partyId, guid }: Instans) {
        await expect(this.presentationHeading).toContainText(this.visningsnavn);
        await expect(this.page, "Står fortsatt på instansen").toHaveURL(
            (url) => url.href.includes(`${INSTANS}${partyId}/${guid}`),
        );
    }

    /** Appen har opprettet instansen og står på den. */
    async assertPaInstans() {
        await expect(this.page, "Appen har opprettet instansen").toHaveURL((url) => url.href.includes(INSTANS));
    }

    /**
     * `bruker` er innlogget i appen: appen er lastet, og headeren viser navnet til brukeren.
     * En utlogget bruker sendes til innloggingen og kommer aldri hit.
     */
    async assertLoggedIn(bruker: TestUser) {
        await expect(this.page, "Står i appen").toHaveURL((url) => url.href.includes(this.id));
        await expect(this.presentationHeading, "Appen er lastet").toContainText(this.visningsnavn);
        await expect(this.header, `Headeren viser ${bruker.name}`).toContainText(new RegExp(navnIAppen(bruker), "i"));
    }

    /** Headeren viser at `bruker` fyller ut på vegne av `aktor`: "<bruker> for <aktør>". */
    async assertPaVegneAv(bruker: TestUser, aktor: TestUser) {
        await expect(this.header, `${bruker.name} fyller ut på vegne av ${aktor.name}`).toContainText(
            new RegExp(`${navnIAppen(bruker)}.* ${FOR[this.sprak]} .*${navnIAppen(aktor)}`, "i"),
        );
    }

    /** Appen spør hvem brukeren vil sende inn for, som den gjør når brukeren kan representere andre. */
    async assertAktorvalg() {
        await expect(
            this.page.getByRole("heading", { level: 1, name: HVEM_SENDE_INN_FOR[this.sprak] }),
            "Appen spør hvem brukeren vil sende inn for",
        ).toBeVisible({ timeout: REDIRECT_TIMEOUT });
    }

    /**
     * `bruker` selv i aktørvalget. Personene har personnummeret under navnet, virksomhetene
     * org.nr., og navnet kan stå i en annen rekkefølge enn i testdataene.
     */
    aktorvalgForPerson(bruker: TestUser): Locator {
        return this.page.getByRole("main").getByRole("button", {
            name: new RegExp(`${navnIAppen(bruker)}.*${escapeRegex(PERSONNUMMER[this.sprak])}`, "i"),
        });
    }

    /**
     * Søker etter `aktor` i aktørvalget, en virksomhet på org.nr. eller brukeren selv. Lista viser
     * bare de første aktørene, så for en som representerer mange, kan brukeren selv stå bak
     * "Last flere". Appen får bare de seks første sifrene i fødselsnummeret, fødselsdatoen, og søket
     * på dem treffer også når navnet er forkortet.
     */
    async sokIAktorvalg(aktor: Virksomhet | TestUser) {
        const nummer = "orgnr" in aktor ? aktor.orgnr : aktor.pid.slice(0, 6);
        await this.page.getByRole("main").getByLabel(SOK_ETTER_AKTOR[this.sprak], { exact: true }).fill(nummer);
    }

    /** Appen spør hvem brukeren vil sende inn for, og `aktor` er et av valgene: en virksomhet, eller brukeren selv. */
    async assertKanSendeInnFor(aktor: Virksomhet | TestUser) {
        await this.assertAktorvalg();
        await this.sokIAktorvalg(aktor);
        const valg = "orgnr" in aktor
            ? this.page.getByRole("main").getByRole("button", { name: aktor.orgnr }).first()
            : this.aktorvalgForPerson(aktor);
        await expect(valg, `Appen lar brukeren sende inn for ${"orgnr" in aktor ? aktor.navn : aktor.name}`).toBeVisible();
    }

    /**
     * Oppgaven og siden appen står på, som "Task_1/Side1". Rett etter at instansen er opprettet,
     * står bare instansen i adressen, så den venter til siden også står der.
     */
    async aktivSide(): Promise<string> {
        await expect(this.page, "Appen står på en side i skjemaet").toHaveURL(SIDE);
        return this.page.url().match(SIDE)![1];
    }

    /** Appen står på `side` i `instans`, der `side` er oppgaven og siden, som fra {@link aktivSide}. */
    async assertPaSide({ partyId, guid }: Instans, side: string) {
        await expect(this.page, `Appen står på ${side}`).toHaveURL(
            (url) => url.href.includes(`${INSTANS}${partyId}/${guid}/${side}`),
        );
    }

    /** Personoppslaget har funnet `bruker`, og fødselsnummeret står i feltet. */
    async assertPersonoppslag(bruker: TestUser) {
        const tekster = PERSONOPPSLAG[this.sprak];
        await expect(
            this.hovedinnhold.getByRole("textbox", { name: tekster.fodselsnummer, exact: true }),
            "Fødselsnummeret står i personoppslaget",
        ).toHaveValue(bruker.pid);
        await expect(
            this.hovedinnhold.getByRole("button", { name: tekster.fjern, exact: true }),
            `Personoppslaget har funnet ${bruker.name}`,
        ).toBeVisible();
    }

    /** Kvitteringen har det innsendte skjemaet som en PDF med navnet på appen. */
    async assertKvitteringHarPdf() {
        await expect(
            this.hovedinnhold.getByRole("link", { name: new RegExp(`${escapeRegex(this.visningsnavn)}\\s*\\.pdf`) }),
            "Kvitteringen har skjemaet som PDF",
        ).toBeVisible();
    }

    /**
     * Går tilbake til dialogen for instansen i innboksen. "Tilbake til innboks" går til dialogen
     * først når appen vet hvilken dialog instansen har, fra dataValues "dialog.id", som
     * altinn-dialogporten-adapter legger på instansen litt etter at den er opprettet. Før det går
     * lenken til innboksen. Appen henter instansen når skjemaet lagres og når siden lastes, så
     * siden lastes på nytt til lenken går til dialogen.
     */
    async gaTilbakeTilDialogen() {
        await expect(async () => {
            try {
                await expect(this.tilbakeTilInnboksLink).toHaveAttribute("href", /%2Finbox%2F/, { timeout: 5_000 });
            } catch (feil) {
                await this.page.reload();
                throw feil;
            }
        }, "Tilbake til innboks går til dialogen").toPass({ timeout: 45_000 });
        await this.tilbakeTilInnboksLink.click();
    }
}
