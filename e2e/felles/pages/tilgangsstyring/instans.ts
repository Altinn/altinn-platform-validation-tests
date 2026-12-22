import { Locator, Page } from "@playwright/test";

import { TestUser } from "../../config/environment";
import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";
import { Instans } from "../apps/app";
import { ETTERNAVN, FODSELSNUMMER, NY_BRUKER } from "./brukere";

// Fra altinn-access-management-frontend (src/localizations): user_rights_page.instances_title,
// instance_detail_page.see_in_inbox, instance_detail_page.add_user_modal.heading og
// common.give_poa. Bokmål er verifisert mot at23 og tt02 (21. desember 2026).
const DELT_FRA_INNBOKS: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Delt fra innboks",
    [Sprak.Nynorsk]: "Delt frå innboks",
    [Sprak.Engelsk]: "Shared from inbox",
};
const SE_I_INNBOKS: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Se i innboks",
    [Sprak.Nynorsk]: "Sjå i innboks",
    [Sprak.Engelsk]: "View in inbox",
};
const NY_BRUKER_DIALOG: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Gi fullmakt til ny bruker",
    [Sprak.Nynorsk]: "Gi fullmakt til ny brukar",
    [Sprak.Engelsk]: "Grant access to new user",
};
const GI_FULLMAKT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Gi fullmakt",
    [Sprak.Nynorsk]: "Gi fullmakt",
    [Sprak.Engelsk]: "Give power of attorney",
};

/**
 * ID-en tilgangsstyring viser for `instans`: de ti siste tegnene i instansen (getInstanceShortId),
 * altså i guid-en. Etiketten "ID" er den samme på alle språk.
 */
export function instansId({ guid }: Instans): string {
    return guid.slice(-10);
}

/**
 * Et skjema eller en melding som er delt fra innboksen, /accessmanagement/ui/poa-overview/instance,
 * og fanen "Delt fra innboks" på Fullmakter, som lister dem. Fra "Del og gi fullmakt" i innboksen
 * er siden forenklet, uten sidemenyen; fra Fullmakter har den sidemenyen og en lenke til
 * innboksen.
 */
export class TilgangsstyringInstansPom {
    readonly deltFraInnboksTab: Locator;

    readonly overskrift: Locator;
    readonly seIInnboksLink: Locator;
    readonly nyBrukerButton: Locator;
    readonly nyBrukerDialog: Locator;
    readonly fodselsnummerInput: Locator;
    readonly etternavnInput: Locator;
    readonly giFullmaktButton: Locator;

    constructor(
        private page: Page,
        private sprak: Sprak,
    ) {
        const hovedinnhold = page.getByRole("main");
        this.deltFraInnboksTab = hovedinnhold.getByRole("tab", { name: DELT_FRA_INNBOKS[sprak], exact: true });

        this.overskrift = hovedinnhold.getByRole("heading", { level: 1 });
        this.seIInnboksLink = hovedinnhold.getByRole("link", { name: SE_I_INNBOKS[sprak], exact: true });
        this.nyBrukerButton = hovedinnhold.getByRole("button", { name: NY_BRUKER[sprak], exact: true });
        this.nyBrukerDialog = page.getByRole("dialog", { name: NY_BRUKER_DIALOG[sprak] });
        this.fodselsnummerInput = this.nyBrukerDialog.getByRole("textbox", { name: FODSELSNUMMER[sprak] });
        this.etternavnInput = this.nyBrukerDialog.getByRole("textbox", { name: ETTERNAVN[sprak] });
        this.giFullmaktButton = this.nyBrukerDialog.getByRole("button", { name: GI_FULLMAKT[sprak], exact: true });
    }

    /** Lenken til `instans` på fanen "Delt fra innboks", som har ID-en i navnet: "ID: <id>". */
    deltFraInnboksLenke(instans: Instans): Locator {
        return this.page
            .getByRole("tabpanel", { name: DELT_FRA_INNBOKS[this.sprak] })
            .getByRole("link", { name: new RegExp(`ID: ${instansId(instans)}`) });
    }

    /**
     * `bruker` i lista over dem skjemaet er delt med. Lista har navnet med stor forbokstav og
     * fødselsdatoen, så navnet matches uten store og små bokstaver.
     */
    bruker(bruker: TestUser): Locator {
        return this.page
            .getByRole("main")
            .getByRole("listitem")
            .filter({ hasText: new RegExp(escapeRegex(bruker.name), "i") });
    }

    async apneDeltFraInnboks() {
        await this.deltFraInnboksTab.click();
        await expect(this.deltFraInnboksTab, "Fanen Delt fra innboks er valgt").toHaveAttribute("aria-selected", "true");
    }

    /** Siden viser `instans`, med `tittel`, som er navnet på appen, og ID-en til instansen. */
    async assertViser(instans: Instans, tittel: string) {
        await expect(this.overskrift, "Siden har navnet på appen som overskrift").toHaveText(tittel);
        await expect(this.page.getByRole("main"), `Siden viser ID-en ${instansId(instans)}`).toContainText(
            new RegExp(`ID\\s*:\\s*${instansId(instans)}`),
        );
    }

    /**
     * Gir `bruker` fullmakt til hele skjemaet, som er det dialogen velger selv. Dialogen lukkes
     * først når fullmakten er gitt; feiler det, blir den stående med feilmeldingen.
     */
    async giFullmaktTilNyBruker(bruker: TestUser) {
        await this.nyBrukerButton.click();
        await this.fodselsnummerInput.fill(bruker.pid);
        await this.etternavnInput.fill(bruker.lastName);
        await this.giFullmaktButton.click();
        await expect(this.nyBrukerDialog, `${bruker.name} har fått fullmakt`).toBeHidden();
    }
}
