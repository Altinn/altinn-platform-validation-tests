import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { Instans } from "../apps/app";
import { DIALOG_STATUS, dialogIdSlutt, DialogStatus } from "./dialogside";

// Fra dialogporten-frontend (packages/frontend/src/i18n/resources): filter_bar.add_filter,
// filter_bar.label.updated, filter.date.today, inbox.heading.narrow_scope og expand_scope,
// status.default, inbox.heading.scope.all_folders, dialog.toolbar.move_to_bin, status.bin og
// word.unread. Bokmål er verifisert mot at23 og tt02 (21. desember 2026).
const LEGG_TIL_FILTER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Legg til filter",
    [Sprak.Nynorsk]: "Legg til filter",
    [Sprak.Engelsk]: "Add filter",
};
const DATO: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Dato",
    [Sprak.Nynorsk]: "Dato",
    [Sprak.Engelsk]: "Date",
};
const I_DAG: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "I dag",
    [Sprak.Nynorsk]: "I dag",
    [Sprak.Engelsk]: "Today",
};
const BEGRENS_SOKET_TIL: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Begrens søket til",
    [Sprak.Nynorsk]: "Avgrens søket til",
    [Sprak.Engelsk]: "Narrow search to",
};
const UTVID_SOKET_TIL: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Utvid søket til",
    [Sprak.Nynorsk]: "Utvid søket til",
    [Sprak.Engelsk]: "Expand search to",
};
const INNBOKS: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Innboks",
    [Sprak.Nynorsk]: "Innboks",
    [Sprak.Engelsk]: "Inbox",
};
const ALLE_MAPPER: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Alle mapper",
    [Sprak.Nynorsk]: "Alle mapper",
    [Sprak.Engelsk]: "All folders",
};
const FLYTT_TIL_PAPIRKURVEN: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Flytt til papirkurven",
    [Sprak.Nynorsk]: "Flytt til papirkorg",
    [Sprak.Engelsk]: "Move to bin",
};
const PAPIRKURV: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Papirkurv",
    [Sprak.Nynorsk]: "Papirkorg",
    [Sprak.Engelsk]: "Bin",
};
const ULEST: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Ulest",
    [Sprak.Nynorsk]: "Ulest",
    [Sprak.Engelsk]: "Unread",
};

/**
 * Hvor lenge en ny dialog får på å komme i lista. En instans brukeren har opprettet selv, kommer
 * etter noen sekunder; det er fullmakter innboksen bruker et kvarter på, se DIALOGPORTEN_TIMEOUT.
 */
const NY_DIALOG_TIMEOUT = 45_000;

/**
 * Lista i innboksen, med filtrene, mappene søket gjelder og menyen på hver dialog. Med et filter
 * søker innboksen i alle mapper, og kan begrenses til én.
 */
export class ArbeidsflateDialoglistePom {
    readonly leggTilFilterButton: Locator;
    readonly begrensSoket: Locator;
    readonly utvidSoket: Locator;

    constructor(
        private page: Page,
        private sprak: Sprak,
    ) {
        const hovedinnhold = page.getByRole("main");
        this.leggTilFilterButton = hovedinnhold.getByRole("button", { name: LEGG_TIL_FILTER[sprak], exact: true });
        this.begrensSoket = hovedinnhold.getByRole("paragraph").filter({ hasText: BEGRENS_SOKET_TIL[sprak] });
        this.utvidSoket = hovedinnhold.getByRole("paragraph").filter({ hasText: UTVID_SOKET_TIL[sprak] });
    }

    /** Raden for dialogen til `instans`, med lenken til dialogen og menyen. */
    rad(instans: Instans): Locator {
        return this.page
            .getByRole("main")
            .getByRole("listitem")
            .filter({ has: this.page.locator(`a[href*="${dialogIdSlutt(instans)}"]`) });
    }

    async filtrerPaDatoIDag() {
        await this.leggTilFilterButton.click();
        await this.page.getByRole("menuitem", { name: DATO[this.sprak], exact: true }).click();
        await this.page.getByRole("option", { name: I_DAG[this.sprak], exact: true }).click();
    }

    async begrensSoketTilInnboksen() {
        await this.begrensSoket.getByRole("button", { name: INNBOKS[this.sprak], exact: true }).click();
    }

    async utvidSoketTilAlleMapper() {
        await this.utvidSoket.getByRole("button", { name: ALLE_MAPPER[this.sprak], exact: true }).click();
    }

    /**
     * Venter til dialogen for `instans` står i lista. Dialogporten lager dialogen litt etter at
     * appen har opprettet instansen, og lista oppdaterer seg ikke selv, så den lastes på nytt.
     * Filtrene står i adressen og blir med.
     */
    async ventPaRad(instans: Instans) {
        await expect(async () => {
            await this.page.reload();
            await expect(this.rad(instans)).toBeVisible({ timeout: 5_000 });
        }, `Instansen ${instans.guid} står i lista`).toPass({ timeout: NY_DIALOG_TIMEOUT, intervals: [2_000] });
    }

    /** Dialogen for `instans` står i lista med `status`, og er ikke åpnet. */
    async assertUlest(instans: Instans, status: DialogStatus) {
        const rad = this.rad(instans);
        await expect(rad, `Dialogen har status ${DIALOG_STATUS[status][this.sprak]}`).toContainText(DIALOG_STATUS[status][this.sprak]);
        await expect(rad, "Dialogen er merket som ulest").toContainText(ULEST[this.sprak]);
    }

    async flyttTilPapirkurven(instans: Instans) {
        // Menyknappen heter "Åpne meny: <tittel>", fra altinn-components; den er den eneste knappen i raden.
        await this.rad(instans).getByRole("button").click();
        await this.page.getByRole("menuitem", { name: FLYTT_TIL_PAPIRKURVEN[this.sprak], exact: true }).click();
    }

    /** Dialogen for `instans` er merket med at den ligger i papirkurven. */
    async assertIPapirkurven(instans: Instans) {
        await expect(
            this.rad(instans).getByText(PAPIRKURV[this.sprak], { exact: true }),
            "Dialogen er merket med at den ligger i papirkurven",
        ).toBeVisible();
    }
}
