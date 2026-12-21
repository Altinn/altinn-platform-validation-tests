import { BrowserContext, Page, test as base } from "@playwright/test";
import { TestAppConfig, Urler } from "felles/config/environment";
import { Sprak } from "felles/config/sprak";
import { lagSider, Sider } from "felles/pages/sider";

/** En egen nettleserøkt, med sine egne cookies, ved siden av testens `page`. */
export type Sesjon = Sider & { page: Page };

export const sesjonFixture = base.extend<{
    nySesjon: () => Promise<Sesjon>;
    urler: Urler;
    mockporten: boolean;
    testAppConfig: TestAppConfig;
    sprak: Sprak;
}>({
    urler: [{} as Urler, { option: true }],
    mockporten: [false, { option: true }],
    testAppConfig: [{} as TestAppConfig, { option: true }],
    sprak: ["" as Sprak, { option: true }],

    // For tester med flere brukere: hver bruker logger inn i sin egen økt, så ingen
    // arver noe fra den forrige. Den nye konteksten får projectets enhetsinnstillinger,
    // og lukkes når testen er ferdig.
    nySesjon: async ({ browser, urler, mockporten, testAppConfig, sprak, viewport }, use) => {
        const kontekster: BrowserContext[] = [];

        await use(async () => {
            const kontekst = await browser.newContext({ viewport });
            kontekster.push(kontekst);
            const page = await kontekst.newPage();
            return { page, ...lagSider(page, { urler, mockporten, testAppConfig, sprak }) };
        });

        await Promise.all(kontekster.map((kontekst) => kontekst.close()));
    },
});
