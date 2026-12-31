import { expect, test } from "../../fixtures/test";

// Altinn 2 er stengt, men gamle bokmerker og lenker til profilen der skal føre til den nye
// profilen. Testene logger ikke inn: de sjekker bare hvor adressen videresendes, før den nye
// profilen sender brukeren til innlogging.
const ALTINN2_PROFIL = "/ui/Profile";

// Den gamle adressen lå på infoportalens vert uten "info.", for eksempel tt02.altinn.no.
const altinn2Vert = (infoportal: string) => new URL(infoportal).host.replace(/^info\./, "");

test("Altinn 2-adressen til profilen videresendes til den nye profilen", { tag: ["@at23", "@tt02", "@prod"] }, async ({
    page,
    urler,
}) => {
    const response = await page.goto(`https://${altinn2Vert(urler.infoportal)}${ALTINN2_PROFIL}`);

    expect(response?.url(), "Adressen videresendes til den nye profilen").toBe(`${urler.arbeidsflate}/profile`);
    expect(response?.status(), "Statuskoden fra den nye profilen").toBe(200);
});

// Bare i prod: at23 og tt02 har ingen adresse med www.
test("Altinn 2-adressen til profilen videresendes til den nye profilen, også med www", { tag: ["@prod"] }, async ({
    page,
    urler,
}) => {
    // Kjent feil i prod, funnet 21. desember 2026: www.altinn.no/ui/Profile videresendes til
    // info.altinn.no/ui/Profile, som svarer 410 Gone med en blank side. Uten www virker adressen,
    // og www.altinn.no/ui/Messagebox videresendes riktig til innboksen, så det er bare
    // videresendingen av profilen med www som mangler. Når den er på plass, feiler testen med
    // "Expected to fail, but passed", og da skal test.fail fjernes.
    test.fail(true, "www.altinn.no/ui/Profile ender på info.altinn.no/ui/Profile, som svarer 410");

    const response = await page.goto(`https://www.${altinn2Vert(urler.infoportal)}${ALTINN2_PROFIL}`);

    expect(response?.url(), "Adressen videresendes til den nye profilen").toBe(`${urler.arbeidsflate}/profile`);
    expect(response?.status(), "Statuskoden fra den nye profilen").toBe(200);
});
