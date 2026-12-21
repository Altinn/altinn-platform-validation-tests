import { test as base } from "@playwright/test";
import { Urler } from "felles/config/environment";
import { Sprak } from "felles/config/sprak";
import { TilgangsstyringForsidePom } from "felles/pages/tilgangsstyring/forside";

export const tilgangsstyringFixture = base.extend<{
    tilgangsstyring: TilgangsstyringForsidePom;
    urler: Urler;
    sprak: Sprak;
}>({
    urler: [{} as Urler, { option: true }],
    sprak: ["" as Sprak, { option: true }],

    tilgangsstyring: async ({ page, urler, sprak }, use) => {
        await use(new TilgangsstyringForsidePom(page, urler.tilgangsstyring, sprak));
    },
});
