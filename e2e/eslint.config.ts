import eslint from "@eslint/js";
import { defineConfig } from "eslint/config";
import jsdoc from "eslint-plugin-jsdoc";
import playwright from "eslint-plugin-playwright";
import simpleImportSort from "eslint-plugin-simple-import-sort";
import stylistic from "@stylistic/eslint-plugin";
import unusedImports from "eslint-plugin-unused-imports";
import tseslint from "typescript-eslint";

// Lint for arbeidsområdene felles/, playwright/ og cucumber/. K6 og testudo-web har sine egne.
export default defineConfig(
    {
        ignores: [
            "**/playwright-report/",
            "**/test-results/",
            "**/blob-report/",
            "**/playwright/.cache/",
            "**/dist/",
            "cucumber/reports/",
        ],
    },

    eslint.configs.recommended,
    ...tseslint.configs.recommended,

    {
        files: [
            "felles/pages/**/*.ts",
            "felles/config/**/*.ts",
            "playwright/tests/**/*.ts",
            "playwright/fixtures/**/*.ts",
            "playwright/playwright.config.ts",
            "cucumber/features/**/*.ts",
        ],

        plugins: {
            jsdoc,
            playwright,
            "@stylistic": stylistic,
            "simple-import-sort": simpleImportSort,
            "unused-imports": unusedImports,
        },

        rules: {
            ...playwright.configs["flat/recommended"].rules,

            // Playwright
            "playwright/no-skipped-test": "warn",
            "playwright/no-focused-test": "error",
            "playwright/no-wait-for-timeout": "error",
            "playwright/prefer-web-first-assertions": "error",
            "playwright/expect-expect": "off",

            // General
            "no-trailing-spaces": "error",
            "no-multiple-empty-lines": ["error", { max: 1 }],

            // Imports
            "unused-imports/no-unused-imports": "error",
            "simple-import-sort/imports": "error",
            "simple-import-sort/exports": "error",

            // Formatting
            "@stylistic/eol-last": ["error", "always"],
            "@stylistic/indent": ["error", 4],
            "@stylistic/comma-spacing": [
                "error",
                {
                    before: false,
                    after: true,
                },
            ],
            "@stylistic/linebreak-style": ["error", "unix"],
            "@stylistic/quotes": ["error", "double"],
            "@stylistic/semi": ["error", "always"],
            "jsdoc/check-alignment": "error",

            // Spacing around blocks/statements
            "padding-line-between-statements": [
                "error",
                { blankLine: "always", prev: "import", next: "*" },
                { blankLine: "any", prev: "import", next: "import" },
            ],
        },
    },

    // Cucumber-stegene har ingen test-blokk rundt seg.
    {
        files: ["cucumber/features/**/*.ts"],
        rules: {
            "playwright/no-standalone-expect": "off",
        },
    },

    // Cucumber-testene bruker page objectene utenfor test-runneren, der Playwrights expect
    // venter fem sekunder og ikke det playwright.config.ts sier.
    {
        files: ["felles/pages/**/*.ts"],
        rules: {
            "no-restricted-imports": ["error", {
                paths: [{
                    name: "@playwright/test",
                    importNames: ["expect"],
                    message: "Ta expect fra helpers/expect, så page objectet venter like lenge under Cucumber.",
                }],
            }],
        },
    },
);
