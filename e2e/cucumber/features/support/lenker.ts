import { defineParameterType } from "@cucumber/cucumber";
import { expect } from "felles/helpers/expect";
import { REDIRECT_TIMEOUT } from "felles/pages/felles/navigasjon";
import { InfoportalForsidePom } from "felles/pages/infoportal/forside";

import { AltinnWorld } from "./world";

/** En direktelenke stegene kan nevne, som {lenke}: hvor den går, og hva en utlogget bruker ser der. */
export type Lenke = {
    url(world: AltinnWorld): string;
    assertIkkeInnlogget(world: AltinnWorld): Promise<void>;
};

/** Skjemaoversikten i infoportalen. Den er åpen, som forsiden, og har samme header. */
export function skjemaoversikt({ page, sider }: AltinnWorld): InfoportalForsidePom {
    return new InfoportalForsidePom(page, `${sider.infoportal.url}/skjemaoversikt`, sider.arbeidsflate.sprak);
}

/** Står på skjemaoversikten, med eller uten skråstrek til slutt, og ikke på en annen side i infoportalen. */
export async function assertPaSkjemaoversikten({ page }: AltinnWorld) {
    await expect(page, "Står på skjemaoversikten").toHaveURL((url) => url.pathname.startsWith("/skjemaoversikt"));
}

/**
 * Altinn 2 lå på Altinns eget domene, for eksempel tt02.altinn.no. Cloudflare sender de gamle
 * adressene videre til Altinn 3 med en 301.
 */
const altinn2 = ({ sider }: AltinnWorld): string => sider.infoportalSkjemaoversikt.altinnUrl;

async function assertVidereTilAltinn3(world: AltinnWorld) {
    await expect
        .poll(() => new URL(world.page.url()).origin, { message: "Den gamle adressen sendes videre til Altinn 3" })
        .not.toBe(altinn2(world));
}

const LENKER: Record<string, Lenke> = {
    "infoportalens skjemaoversikt": {
        url: (world) => skjemaoversikt(world).url,
        assertIkkeInnlogget: async (world) => {
            await assertPaSkjemaoversikten(world);
            await skjemaoversikt(world).assertLoggedOut(world.user);
        },
    },
    "Altinn 2-profilen": {
        url: (world) => `${altinn2(world)}/ui/Profile`,
        assertIkkeInnlogget: async (world) => {
            await assertVidereTilAltinn3(world);
            await world.sider.arbeidsflateProfil.assertLoggedOut(world.user);
        },
    },
    "Altinn 2-innboksen": {
        url: (world) => `${altinn2(world)}/ui/Messagebox`,
        assertIkkeInnlogget: async (world) => {
            await assertVidereTilAltinn3(world);
            await world.sider.arbeidsflate.assertLoggedOut(world.user);
        },
    },
    // brukermonster-test-app, som de andre testene bruker. Appen i #613 er ikke deployet, se sso.feature.
    "en Altinn 3-app": {
        url: (world) => world.sider.app.url,
        // Appen har ingen utlogget visning, så en utlogget bruker sendes alltid til ID-porten.
        assertIkkeInnlogget: async ({ sider }) => {
            await expect(sider.innlogging.testIdHoytNivaaLink, "Appen sender brukeren til ID-porten")
                .toBeVisible({ timeout: REDIRECT_TIMEOUT });
        },
    },
};

defineParameterType({
    name: "lenke",
    regexp: new RegExp(Object.keys(LENKER).join("|")),
    transformer: (navn: string) => LENKER[navn],
});
