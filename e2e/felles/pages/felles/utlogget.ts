import { Page } from "@playwright/test";

import { TestUser } from "../../config/environment";
import { expect } from "../../helpers/expect";
import { REDIRECT_TIMEOUT } from "./navigasjon";

/**
 * Hva en flate bak innlogging viser en utlogget bruker. Arbeidsflaten, profilen og
 * tilgangsstyringen svarer likt her, så påstanden står ett sted.
 *
 * Uten sesjon sender alle tre brukeren til ID-porten, så det er ID-porten som sjekkes
 * først. Det er noe som vises, og noe en innlogget bruker aldri får se. At navnet ikke
 * vises, sier ikke nok alene: flatene rendrer headeren før navnet, så det stemmer en
 * liten stund for en innlogget bruker også.
 *
 * "Logg inn" i headeren er heller ikke nok. Headeren viser det når den ikke har noen
 * aktør å vise, og i tilgangsstyring skjer det også for en innlogget bruker, når
 * aktørlista er hentet før profilen (sett i tt02 22. desember 2026).
 *
 * At sesjonen faktisk er borte er det `InnloggingPom.loggUt` venter på, på
 * cookiene, og det er den påstanden som ikke kan lures av et skjermbilde.
 *
 * @param page Siden som skal være utlogget.
 * @param user Brukeren som var innlogget, og hvis navn ikke skal vises lenger.
 */
export async function assertFlateUtlogget(page: Page, user: TestUser) {
    // Samme lenke som `InnloggingPom.testIdHoytNivaaLink`. Den kan ikke importeres hit, siden
    // innloggingen selv importerer tilgangsstyringen, som bruker denne fila.
    await expect(
        page.getByRole("link", { name: /TestID på nivå høyt/i }),
        "Brukeren er sendt til ID-porten for å logge inn"
    ).toBeVisible({ timeout: REDIRECT_TIMEOUT });

    await expect(
        page.getByText(user.name).first(),
        "Brukerens navn vises ikke"
    ).toBeHidden();
}
