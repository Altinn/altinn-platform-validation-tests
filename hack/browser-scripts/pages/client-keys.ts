import { expect, Page } from "@playwright/test";

const KID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export type GeneratedKey = {
    kid: string;
    expires: string;
    privateKeyPem: string;
};

/** The Nøkler tab on a client. Each key is a card headed by its kid. */
export class ClientKeysPom {
    constructor(private page: Page) {}

    async goto(clientId: string) {
        await this.page.goto(`/clients/${clientId}`);
        await this.page.getByRole("tab", { name: "Nøkler" }).click();
        await expect(this.page.getByRole("heading", { name: "Nøkler på klienten" })).toBeVisible();
    }

    async kids(): Promise<string[]> {
        return this.page.getByRole("tabpanel").getByRole("heading", { name: KID }).allInnerTexts();
    }

    /**
     * Lets Sjølvbetjening generate a key pair, copies the private key as PEM from the
     * clipboard and saves the public key. The kid is set by the server, so it is the
     * one heading that was not there before.
     */
    async addGeneratedKey(): Promise<GeneratedKey> {
        const kidsBefore = await this.kids();

        await this.page.getByRole("tabpanel").getByRole("button", { name: "Legg til" }).click();
        const dialog = this.page.getByRole("dialog").filter({ hasText: "Legg til nøkkel" });
        await dialog.getByRole("checkbox", { name: "Få en generert nøkkel" }).check();
        await dialog.getByRole("button", { name: "Generer nøkkel" }).click();

        await dialog.getByRole("button", { name: "Kopier til utklippstavlen" }).click();
        const privateKeyPem = (await this.page.evaluate(() => navigator.clipboard.readText())).trim();
        expect(privateKeyPem.startsWith("-----BEGIN PRIVATE KEY-----")).toBe(true);

        await dialog.getByRole("button", { name: "Lagre" }).click();
        await expect(dialog).toBeHidden();

        const kidHeadings = this.page.getByRole("tabpanel").getByRole("heading", { name: KID });
        await expect(kidHeadings).toHaveCount(kidsBefore.length + 1);
        const newKids = (await this.kids()).filter((kid) => !kidsBefore.includes(kid));
        expect(newKids).toHaveLength(1);

        return { kid: newKids[0], expires: await this.expires(newKids[0]), privateKeyPem };
    }

    /** The "Utløper" date on the key's card, as YYYY-MM-DD. */
    async expires(kid: string): Promise<string> {
        const card = this.page
            .locator(".ds-card")
            .filter({ has: this.page.getByRole("heading", { name: kid }) });
        const [, day, month, year] = (await card.innerText()).match(/Utløper\s+(\d{2})\.(\d{2})\.(\d{4})/)!;
        return `${year}-${month}-${day}`;
    }
}
