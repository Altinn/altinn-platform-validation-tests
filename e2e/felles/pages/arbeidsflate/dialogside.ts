import { Locator, Page } from "@playwright/test";

import { Sprak } from "../../config/sprak";
import { expect } from "../../helpers/expect";
import { escapeRegex } from "../../helpers/regex";
import { Instans } from "../apps/app";

/**
 * Slutten av id-en til dialogen for `instans`. Dialog-id-en er guid-en til instansen med et nytt
 * tidsstempel foran (ToVersion7 i altinn-dialogporten-adapter), så siste ledd er likt.
 */
export function dialogIdSlutt({ guid }: Instans): string {
    return guid.split("-").at(-1)!;
}

/** Statusene til en dialog for en app-instans, fra status.* i dialogporten-frontend. */
export type DialogStatus = "utkast" | "tilBehandling";

export const DIALOG_STATUS: Record<DialogStatus, Record<Sprak, string>> = {
    utkast: {
        [Sprak.Bokmaal]: "Utkast",
        [Sprak.Nynorsk]: "Utkast",
        [Sprak.Engelsk]: "Draft",
    },
    tilBehandling: {
        [Sprak.Bokmaal]: "Til behandling",
        [Sprak.Nynorsk]: "Til behandling",
        [Sprak.Engelsk]: "Awaiting",
    },
};

// Fra dialogporten-frontend (altinn.delegate_access).
const DEL_OG_GI_FULLMAKT: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Del og gi fullmakt",
    [Sprak.Nynorsk]: "Del og gi fullmakt",
    [Sprak.Engelsk]: "Share and give power of attorney",
};
// Fra altinn-dialogporten-adapter (StorageDialogportenDataMerger), handlingen når instansen er sendt inn.
const SE_INNSENDT_SKJEMA: Record<Sprak, string> = {
    [Sprak.Bokmaal]: "Se innsendt skjema",
    [Sprak.Nynorsk]: "Sjå innsendt skjema",
    [Sprak.Engelsk]: "See submitted form",
};

/**
 * Dialogsiden i innboksen, /inbox/{dialogId}, for en app-instans. Handlingene som også brukes
 * fra andre tester, som "Gå til skjemautfylling", står i `ArbeidsflateForsidePom`.
 */
export class ArbeidsflateDialogsidePom {
    readonly dialog: Locator;
    readonly delOgGiFullmaktLink: Locator;
    readonly seInnsendtSkjemaLink: Locator;

    constructor(
        private page: Page,
        private sprak: Sprak,
    ) {
        this.dialog = page.getByRole("main").getByRole("article");
        // Står i verktøylinja under dialogen, utenfor selve dialogen.
        this.delOgGiFullmaktLink = page.getByRole("main").getByRole("link", { name: DEL_OG_GI_FULLMAKT[sprak], exact: true });
        this.seInnsendtSkjemaLink = this.dialog.getByRole("link", { name: SE_INNSENDT_SKJEMA[sprak], exact: true });
    }

    /** Innboksen viser dialogen for `instans`, med `tittel`, som er navnet på appen. */
    async assertViser(instans: Instans, tittel: string) {
        await expect(this.page, `Står på dialogen for instansen ${instans.guid}`).toHaveURL(
            new RegExp(`/inbox/[^/?]*${escapeRegex(dialogIdSlutt(instans))}/?(\\?.*)?$`),
        );
        await expect(this.dialog.getByRole("heading", { level: 2 }).first(), "Dialogen har navnet på appen").toContainText(tittel);
    }

    /**
     * Dialogen har `status`. Dialogporten oppdaterer dialogen litt etter at instansen er endret,
     * og siden oppdaterer seg ikke selv, så den lastes på nytt til statusen er der.
     */
    async assertStatus(status: DialogStatus) {
        const tekst = this.dialog.getByText(DIALOG_STATUS[status][this.sprak], { exact: true });
        await expect(async () => {
            if (!(await tekst.isVisible())) {
                await this.page.reload();
            }
            await expect(tekst).toBeVisible({ timeout: 5_000 });
        }, `Dialogen har status ${DIALOG_STATUS[status][this.sprak]}`).toPass({ timeout: 30_000 });
    }

    async delOgGiFullmakt() {
        await this.delOgGiFullmaktLink.click();
    }
}
