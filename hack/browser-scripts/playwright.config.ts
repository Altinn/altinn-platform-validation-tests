import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
    testDir: "./tests",
    workers: 1,
    retries: 0,
    timeout: 120_000,
    reporter: "list",
    use: {
        ...devices["Desktop Chrome"],
        baseURL: "https://sjolvbetjening.test.samarbeid.digdir.no",
        // The private key is copied from the page with "Kopier til utklippstavlen".
        permissions: ["clipboard-read", "clipboard-write"],
        // The private key is shown on the page, so nothing may record it.
        trace: "off",
        screenshot: "off",
        video: "off",
    },
});
