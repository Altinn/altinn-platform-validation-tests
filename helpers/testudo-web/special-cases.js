// Special cases: test subjects that testudo cannot find by searching Tenor,
// but that the tests in this repository already use, such as persons with
// thousands of parties. Each case lists its test data per environment, with
// links to where it is used in Altinn and to where it comes from. The data is
// copied from the tests, which say it drifts over time; the source link says
// where to check it.

import { accessManagementUrl, appsUrl, arbeidsflateUrl } from "./links.js";

const repo = "https://github.com/Altinn/altinn-platform-validation-tests/blob/main/";
const amFrontend = "https://github.com/Altinn/altinn-access-management-frontend/blob/main/src/apps/Altinn.AMUI/frontend/playwright/";

/**
 * @typedef {{label: string, value: string, copy?: boolean}} Fact
 * @typedef {{title: string, facts: Fact[], note?: string}} Subject
 * @typedef {{text: string, href: string}} Link
 */

/**
 * A special case.
 *
 * @typedef {object} SpecialCase
 * @property {string} id A name for it, for the page.
 * @property {string} title What the test subjects are.
 * @property {string} icon The icon, from icons.js.
 * @property {string} summary One line about them.
 * @property {string} use What to test with them.
 * @property {{[env: string]: Subject[]}} subjects The test subjects in each environment.
 * @property {function(string): Link[]} links The pages in Altinn to test, for an environment.
 * @property {Link[]} sources Where the test data comes from.
 * @property {string} [missing] What is missing, if anything.
 */

/**
 * A person to log in as, with how many of something they have.
 *
 * @param {string} pid The fødselsnummer.
 * @param {string} name The name, or empty if the tests do not say.
 * @param {string} count How many they can act for, e.g. "på vegne av ≈ 15 000".
 * @returns {Subject} The subject.
 */
function person(pid, name, count) {
    // Without a name, the number is the title.
    const facts = [{ label: "Fødselsnr.", value: pid, copy: true }];
    if (name) {
        facts.push({ label: "Handler", value: count });
    }
    return { title: name || `Handler ${count}`, facts };
}

/**
 * Who to log in as, with the name, so the person is easy to find.
 *
 * @param {string} pid The fødselsnummer.
 * @param {string} name The name in Register.
 * @returns {Fact[]} The facts.
 */
function login(pid, name) {
    return [{ label: "Logg inn som", value: pid, copy: true }, { label: "Navn", value: name }];
}

/**
 * A person who gets consent requests of one kind from the tests. The person
 * gives the consent on their own behalf, so they act on behalf of
 * themselves.
 *
 * @param {string} pid The fødselsnummer, to log in with.
 * @param {string} name The name in Register.
 * @param {string} kind What kind of consent requests.
 * @param {string} [note] More about the person.
 * @returns {Subject} The subject.
 */
function consentPerson(pid, name, kind, note) {
    return { title: kind, facts: [...login(pid, name), { label: "Handle på vegne av", value: name }], note };
}

/** @type {SpecialCase[]} */
export const specialCases = [
    {
        id: "many-parties",
        title: "Personer som kan handle på vegne av mange",
        icon: "people",
        summary: "Personer som kan handle på vegne av tusenvis av virksomheter og personer.",
        use: "Aktørvalget, «Alle virksomheter» i arbeidsflaten, og ytelsen til authorized parties.",
        subjects: {
            tt02: [
                person("06095101567", "", "på vegne av ≈ 48 000"),
                person("22877497392", "PRODUKTIV KJEDE", "på vegne av ≈ 15 000"),
                person("05897398887", "SNILL AMBISJON", "på vegne av ≈ 15 000"),
                person("13886499404", "MUSIKALSK DOKTORGRAD", "på vegne av ≈ 13 000"),
                person("14836599080", "USYMMETRISK BAKTANKE", "på vegne av 6 088"),
                person("24856398710", "SIKKER AKTOR", "på vegne av 5 795"),
            ],
            at23: [
                person("22877497392", "PRODUKTIV KJEDE", "på vegne av ≈ 15 000"),
                person("13886499404", "MUSIKALSK DOKTORGRAD", "på vegne av ≈ 13 000"),
                person("14836599080", "USYMMETRISK BAKTANKE", "på vegne av ≈ 6 000"),
                person("24856398710", "SIKKER AKTOR", "på vegne av 5 784"),
                person("30867297010", "STANDHAFTIG BEVILLING", "på vegne av 5 517"),
                person("11866598926", "OPTIMISTISK HANDEL", "på vegne av 5 513"),
            ],
            yt01: [
                person("20041065185", "", "på vegne av ≈ 95 000"),
                person("14022216091", "", "på vegne av ≈ 80 000"),
                person("21070450361", "", "på vegne av ≈ 47 000"),
                person("10121251049", "", "på vegne av ≈ 30 000"),
            ],
        },
        links: (env) => [
            { text: "Arbeidsflaten", href: arbeidsflateUrl(env) },
            { text: "Fullmakter jeg har fått", href: accessManagementUrl(env, "received-from") },
        ],
        sources: [
            { text: "K6: authorized parties for brukere som kan handle på vegne av mange", href: `${repo}K6/api/tests/access-management/resource-owner/get-authorized-parties/for-user-many-parties/end-users.js` },
            { text: "K6: åpne arbeidsflaten", href: `${repo}K6/browser/arbeidsflate/open-arbeidsflate.js` },
        ],
    },
    {
        id: "many-consents",
        title: "Personer med mange samtykker",
        icon: "check-circle",
        summary: "Personer som får nye samtykkeforespørsler hver ukedag fra Playwright-testene i tilgangsstyring.",
        use: "Aktive samtykker og samtykkeloggen, med samtykker av ulike typer, godkjente og avviste.",
        subjects: Object.fromEntries(["at22", "at23", "tt02"].map((env) => [env, [
            consentPerson("10829996974", "IVRIG FOLDBYGG", "Standard samtykke"),
            consentPerson("15811148722", "OPPFYLLENDE KRAGE", "Samtykke med krav"),
            consentPerson("10916898504", "TOÅRIG FLYPLASS", "Fullmakt til å utføre en tjeneste"),
            consentPerson("28818798565", "SART SVERM", "Lånesøknad"),
            consentPerson("13874899199", "LYSTIG TORSDAG", "Enkelt samtykke, med metadata"),
            consentPerson("54927600946", "SKYFRI SYKKEL", "Avviste samtykker", "D-nummer."),
            {
                title: "Samtykke fra virksomhet til virksomhet",
                facts: [
                    ...login("12867198324", "GJESTFRI BASS"),
                    { label: "Handle på vegne av", value: "SAKTE USYMMETRISK ISBJØRN SA" },
                    { label: "Org.nr.", value: "314250184", copy: true },
                ],
                note: "Godkjenner med Altinn 2-rollen Utfyller/innsender, som ressursen er satt opp med.",
            },
            {
                title: "eBevis, via Maskinporten",
                facts: [
                    ...login("09917096101", "UVIRKSOM HALVØY"),
                    { label: "Handle på vegne av", value: "ALMINNELIG UNDERFUNDIG PUMA" },
                    { label: "Org.nr.", value: "312530422", copy: true },
                ],
            },
        ]])),
        links: (env) => [
            { text: "Aktive samtykker", href: accessManagementUrl(env, "consent/active") },
            { text: "Samtykkelogg", href: accessManagementUrl(env, "consent/log") },
        ],
        sources: [
            { text: "Tilgangsstyring: testdata for samtykke", href: `${amFrontend}e2eTests/altinn3/consent/helper/consentTestdata.ts` },
            { text: "consent.spec.ts", href: `${amFrontend}e2eTests/altinn3/consent/consent.spec.ts` },
        ],
    },
    {
        id: "system-users",
        title: "Systembrukere",
        icon: "gear",
        summary: "Virksomheter med systembrukere, og personene som kan styre dem.",
        use: "Oversikten over systembrukere, endringsforespørsler med sideinndeling, og godkjenning av forespørsler.",
        subjects: {
            tt02: [
                {
                    title: "DYREBAR FIRKANTET TIGER AS – kunde med 120 endringsforespørsler",
                    facts: [
                        { label: "Org.nr.", value: "313490114", copy: true },
                        ...login("03874998779", "MARITIM HANDELSMANN"),
                        { label: "System", value: "312605031_PaginationChangeRequests" },
                    ],
                    note: "Daglig leder kan godkjenne. 120 ventende endringsforespørsler, så lista har tre sider.",
                },
                {
                    title: "SJELDEN KJENT PUMA – leverandør med egen Maskinporten-klient",
                    facts: [
                        { label: "Org.nr.", value: "313175650", copy: true },
                        ...login("09926196194", "UNØYAKTIG KONFERANSE"),
                        { label: "System", value: "313175650_ForretningsføringLeverandør" },
                    ],
                    note: "Logg inn som daglig leder for å se systemet i systemregisteret. Brukes til systembrukertoken, bare i tt02, siden test.maskinporten.no hører til tt02.",
                },
            ],
            at23: [
                {
                    title: "DYREBAR FIRKANTET TIGER AS – kunde med 120 endringsforespørsler",
                    facts: [
                        { label: "Org.nr.", value: "313490114", copy: true },
                        ...login("03874998779", "MARITIM HANDELSMANN"),
                        { label: "System", value: "312605031_PaginationChangeRequests" },
                    ],
                    note: "Daglig leder kan godkjenne. 120 ventende endringsforespørsler, så lista har tre sider.",
                },
            ],
            at22: [
                {
                    title: "Systembruker som er tilgangsstyrer",
                    facts: [
                        { label: "System", value: "314242726_bruno-systembruker-som-tilgangsstyrer" },
                        { label: "Eier", value: "314242726", copy: true },
                        ...login("30856499983", "OPPRIKTIG KAMEL"),
                    ],
                    note: "Eies av regnskapsføreren ULASTELIG RETTFERDIG TIGER AS. Logg inn som daglig leder.",
                },
            ],
        },
        links: (env) => [
            { text: "Systembrukere", href: accessManagementUrl(env, "systemuser/overview") },
        ],
        sources: [
            { text: "K6: endringsforespørsler for systembrukere", href: `${repo}K6/api/tests/authentication/change-request-system-user/commons.js` },
            { text: "K6: systembrukertoken", href: `${repo}K6/api/tests/authentication/system-user-token/commons.js` },
        ],
    },
    {
        id: "system-user-app",
        title: "Altinn-app som kan sendes inn med systembruker",
        icon: "app",
        summary: "Bruksmønster-testtjenesten, som en systembruker kan instansiere og sende inn.",
        use: "Innsending fra fagsystem via systembruker, fra start til slutt.",
        subjects: {
            tt02: [
                {
                    title: "ttd/brukermonster-test-app",
                    facts: [
                        { label: "Tilgangspakke", value: "Jordbruk" },
                        { label: "Leverandør", value: "313175650 SJELDEN KJENT PUMA" },
                        { label: "System", value: "313175650_ForretningsføringLeverandør" },
                    ],
                    note: "Appen gir Jordbruk rett til å instansiere, skrive og lese. Systembrukeren får Jordbruk hos kunden.",
                },
                {
                    title: "Kunde som godkjenner systembrukeren",
                    facts: [
                        { label: "Org.nr.", value: "313490114", copy: true },
                        ...login("03874998779", "MARITIM HANDELSMANN"),
                    ],
                    note: "Testen trekker en kunde fra samme liste; dette er den første.",
                },
            ],
        },
        missing: "Bare i tt02: test.maskinporten.no slår opp systembrukere der. Testen ligger foreløpig på en branch.",
        links: (env) => appsUrl(env) ? [{ text: "Bruksmønster-testtjenesten", href: `${appsUrl(env)}/brukermonster-test-app` }] : [],
        sources: [
            { text: "K6: send inn app med systembrukertoken (branch)", href: "https://github.com/Altinn/altinn-platform-validation-tests/blob/test/systembruker-innsending-app/K6/api/tests/authentication/system-user-token/submit-app-instance-with-system-user-token.js" },
        ],
    },
    {
        id: "many-poa-holders",
        title: "Virksomhet med mange fullmaktshavere",
        icon: "building",
        summary: "En virksomhet der tilgangspakkene er gitt til mange personer, opptil 100 på én pakke.",
        use: "Lister over hvem som har en tilgangspakke, og forhåndsvisning av fullmaktshavere.",
        subjects: Object.fromEntries(["at22", "at23", "tt02"].map((env) => [env, [{
            title: "KORREKT LIKEGYLDIG TIGER AS",
            facts: [
                { label: "Org.nr.", value: "311715666", copy: true },
                ...login("24855497162", "SNÅL FORMIDDAG"),
                { label: "Fullmakter", value: "Skatt næring 100, Posttjenester 10, Byggesøknad 5, Plansak 3, Skattegrunnlag 2, Bærekraft 1" },
            ],
            note: "Logg inn som daglig leder og velg virksomheten.",
        }]])),
        links: (env) => [
            { text: "Brukere", href: accessManagementUrl(env, "users") },
            { text: "Fullmaktsoversikt", href: accessManagementUrl(env, "poa-overview") },
        ],
        sources: [
            { text: "altinn-auth#829: testdata", href: "https://github.com/Altinn/altinn-auth/issues/829#issuecomment-5538789708" },
        ],
    },
];
