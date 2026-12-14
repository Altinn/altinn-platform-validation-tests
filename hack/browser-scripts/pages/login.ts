import { expect, Page } from "@playwright/test";

/**
 * Logs in to Sjølvbetjening with TestID as the daglig leder of a synthetic
 * organisation. The login goes through Ansattporten and its organisation picker.
 */
export class LoginPom {
    constructor(private page: Page) {}

    async login(pid: string, orgnr: string) {
        await this.page.goto("/login?returnTo=%2Fclients%2F");
        await this.page.getByRole("link", { name: /Med TestID og syntetisk virksomhet/ }).click();
        await this.page.getByRole("link", { name: /TestId1 med acr substantial/ }).click();

        await this.page.getByRole("textbox", { name: /Personidentifikator/ }).fill(pid);
        await this.page.getByRole("button", { name: "Autentiser" }).click();

        await this.page.getByText(`Org.nr. ${orgnr}`).click();
        await this.page.getByRole("button", { name: "Neste" }).click();

        await expect(this.page).toHaveURL(/\/clients\/?$/);
        await expect(this.page.getByRole("link", { name: "Legg til klient" })).toBeVisible();
    }
}
