import { TestAppConfig, Urler } from "./environment";
import { Sprak } from "./sprak";

/** Alt som skiller ett miljø fra et annet. */
export type Miljo = {
    // TestID finnes ikke i prod, så innloggingen går via Mockporten der.
    mockporten: boolean;
    testAppConfig: (sprak: Sprak) => TestAppConfig;
    urler: Urler;
};

const bruksmoensterTestApp = (sprak: Sprak): TestAppConfig => ({
    id: "brukermonster-test-app",
    visningsnavn: {
        [Sprak.Bokmaal]: "Bruksmønster-testtjeneste",
        [Sprak.Nynorsk]: "Bruksmønster-testteneste",
        [Sprak.Engelsk]: "Userpattern test service",
    }[sprak],
    tilgangspakke: {
        [Sprak.Bokmaal]: "Fritidsaktiviteter og friluftsliv",
        [Sprak.Nynorsk]: "Fritidsaktivitetar og friluftsliv",
        [Sprak.Engelsk]: "Leisure activities and outdoor life",
    }[sprak],
});

// Miljøene testene kjører mot. Playwright lager projectene sine av dem i
// playwright.config.ts, og Cucumber-testene i ../cucumber bruker dem direkte.
export const miljoer = {
    at23: {
        mockporten: false,
        testAppConfig: bruksmoensterTestApp,
        urler: {
            arbeidsflate: "https://af.at23.altinn.cloud",
            tilgangsstyring: "https://am.ui.at23.altinn.cloud",
            infoportal: "https://info.at23.altinn.cloud",
            platform: "https://platform.at23.altinn.cloud",
            apps: "https://ttd.apps.at23.altinn.cloud/ttd",
        },
    },
    tt02: {
        mockporten: false,
        testAppConfig: bruksmoensterTestApp,
        urler: {
            arbeidsflate: "https://af.tt02.altinn.no",
            tilgangsstyring: "https://am.ui.tt02.altinn.no",
            infoportal: "https://info.tt02.altinn.no",
            platform: "https://platform.tt02.altinn.no",
            apps: "https://ttd.apps.tt02.altinn.no/ttd",
        },
    },
    prod: {
        mockporten: true,
        testAppConfig: bruksmoensterTestApp,
        urler: {
            arbeidsflate: "https://af.altinn.no",
            tilgangsstyring: "https://am.ui.altinn.no",
            infoportal: "https://info.altinn.no",
            platform: "https://platform.altinn.no",
            apps: "https://ttd.apps.altinn.no/ttd",
        },
    },
} satisfies Record<string, Miljo>;

export type MiljoNavn = keyof typeof miljoer;
