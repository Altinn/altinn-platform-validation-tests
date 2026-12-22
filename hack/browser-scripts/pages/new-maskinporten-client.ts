import { expect, Page } from "@playwright/test";

export type NewMaskinportenClient = {
    name: string;
    description: string;
    tokenLifetimeSeconds: number;
    scopes: string[];
};

export class NewMaskinportenClientPom {
    constructor(private page: Page) {}

    /** Creates the client and returns its client ID. */
    async create(client: NewMaskinportenClient): Promise<string> {
        await this.page.goto("/clients/add/maskinporten");

        await this.page.getByRole("textbox", { name: "Visningsnavn" }).fill(client.name);
        await this.page.getByRole("textbox", { name: "Beskrivelse" }).fill(client.description);
        await this.page
            .getByRole("textbox", { name: "Access token levetid" })
            .fill(String(client.tokenLifetimeSeconds));

        await this.page.getByRole("button", { name: "Legg til scope" }).click();
        const scopePicker = this.page.getByRole("dialog").filter({ hasText: "Legg til nytt scope" });
        for (const scope of client.scopes) {
            // The checkbox name is the scope followed by its description.
            await scopePicker
                .getByRole("checkbox", { name: new RegExp(`^${RegExp.escape(scope)}(\\s|$)`) })
                .check();
        }
        await scopePicker.getByRole("button", { name: "Fullfør" }).click();

        await this.page.getByRole("button", { name: "Opprett" }).click();

        await expect(this.page).toHaveURL(/\/clients\/[0-9a-f-]{36}$/);
        return this.page.url().split("/").pop()!;
    }
}
