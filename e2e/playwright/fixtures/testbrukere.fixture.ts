import { test as base } from "@playwright/test";
import { TestUser } from "felles/config/environment";
import { Testbrukere } from "felles/helpers/testbrukere";
import path from "path";

export const testbrukereFixture = base.extend<{
    testbrukere: Testbrukere;
    user: TestUser;
    miljo: string;
}>({
    miljo: ["", { option: true }],

    // Ingen bruker brukes av mer enn én test per kjøring. Innboksen cacher aktørlisten til en
    // bruker i 12 minutter, så en bruker som kommer tilbake, ser ikke nye fullmakter.
    // Playwright tømmer output-mappa ved start, så reservasjonene gjelder én kjøring.
    testbrukere: async ({ miljo }, use, testInfo) => {
        const katalog = path.join(testInfo.project.outputDir, ".testbrukere", miljo);
        await use(new Testbrukere(miljo, katalog, testInfo.testId));
    },

    // Snarvei for testene som bare trenger én privatperson.
    user: async ({ testbrukere }, use) => {
        const [bruker] = testbrukere.reserver("privatPersonUtenVirksomhet", 1);
        console.log(`Testbruker: ${bruker.name}`);
        await use(bruker);
    },
});
