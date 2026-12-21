import { test as base } from "@playwright/test";
import { Urler } from "felles/config/environment";
import { Sprak } from "felles/config/sprak";
import { InfoportalForsidePom } from "felles/pages/infoportal/forside";

export const infoportalFixture = base.extend<{
    infoportal: InfoportalForsidePom;
    urler: Urler;
    sprak: Sprak;
}>({
    urler: [{} as Urler, { option: true }],
    sprak: ["" as Sprak, { option: true }],

    infoportal: async ({ page, urler, sprak }, use) => {
        await use(new InfoportalForsidePom(page, urler.infoportal, sprak));
    },
});
