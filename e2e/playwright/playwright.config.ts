import "felles/config/dotenv";

import { defineConfig } from "@playwright/test";
import { TestAppConfig, Urler } from "felles/config/environment";
import { miljoer } from "felles/config/miljoer";
import { nettlesere, skjerm } from "felles/config/nettlesere";
import { Sprak, SPRAKNAVN } from "felles/config/sprak";
import { EXPECT_TIMEOUT } from "felles/helpers/expect";

// Bare bokmål inntil appen slutter å mellomlagre språket, se #694.
const sprakene: Sprak[] = ["nb"];

export default defineConfig<{
    miljo: string;
    mockporten: boolean;
    testAppConfig: TestAppConfig;
    urler: Urler;
    sprak: Sprak;
}>({
    testDir: "./tests",
    fullyParallel: true,
    // Minst én retry, slik at en flaky kjøring ikke rapporteres som feil.
    // Traces skrives ved første retry. --retries overstyrer.
    retries: 1,
    reporter: [
        ["html", { open: "never", port: 6060 }],
        ["junit", { outputFile: "test-results.xml" }],
        ["json", { outputFile: "test-results.json" }],
    ],
    timeout: 60000,
    expect: { timeout: EXPECT_TIMEOUT },
    use: {
        trace: "on-first-retry",
        video: "retain-on-failure",
    },

    // Ett project per miljø, nettleser og språk, for eksempel at23-chromium-bokmål. Et miljø
    // kjører bare testene som er tagget med det, for eksempel { tag: ["@at23", "@tt02"] }.
    projects: Object.entries(miljoer).flatMap(([miljo, { testAppConfig, ...options }]) =>
        Object.entries(nettlesere).flatMap(([nettleser, device]) =>
            sprakene.map((sprak) => ({
                name: `${miljo}-${nettleser}-${SPRAKNAVN[sprak]}`,
                grep: new RegExp(`@${miljo}`),
                use: { ...device, viewport: skjerm, ...options, testAppConfig: testAppConfig(sprak), miljo, sprak },
            })),
        ),
    ),
});
