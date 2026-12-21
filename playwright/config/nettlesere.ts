import { Browser, BrowserContext, chromium, devices } from "@playwright/test";

export type { Browser, BrowserContext, Page } from "@playwright/test";

// Større enn standardstørrelsen i devices (1280 × 720), så det er lettere å følge med når
// testene debugges og deles.
export const skjerm = { width: 1920, height: 1080 };

// Bare Chrome inntil videre; Firefox, Edge og Safari er skrudd av, se #619.
export const nettlesere = {
    chromium: devices["Desktop Chrome"],
    // firefox: devices["Desktop Firefox"],
    edge: devices["Desktop Edge"],
    // webkit: devices["Desktop Safari"],
};

/**
 * Starter Chrome for tester som kjører utenfor Playwrights test-runner, som Cucumber-testene.
 * Da bruker de Playwright fra dette prosjektet og ikke en egen kopi, og det må de: Playwright
 * nekter å bli lastet to ganger i samme prosess.
 */
export function startChrome(): Promise<Browser> {
    return chromium.launch();
}

/** En ny kontekst i `browser`, med de samme innstillingene som Chrome-projectene i playwright.config.ts. */
export function nyKontekst(browser: Browser): Promise<BrowserContext> {
    return browser.newContext({ ...nettlesere.chromium, viewport: skjerm });
}
