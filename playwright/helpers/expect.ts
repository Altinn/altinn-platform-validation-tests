import { expect as playwrightExpect } from "@playwright/test";

/** Hvor lenge en påstand venter når den ikke sier noe selv. */
export const EXPECT_TIMEOUT = 10_000;

/**
 * Playwrights expect med `EXPECT_TIMEOUT`, for page objectene og hjelperne. Playwright-testene
 * får den samme timeouten fra playwright.config.ts, men Cucumber kjører page objectene utenfor
 * test-runneren, der standarden er fem sekunder. Med denne venter de like lenge under begge.
 */
export const expect = playwrightExpect.configure({ timeout: EXPECT_TIMEOUT });
