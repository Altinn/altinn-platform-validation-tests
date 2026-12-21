import dotenv from "dotenv";
import path from "path";

// Hemmelighetene kan komme fra shellet eller fra de gitignorerte .env-filene i playwright/.
// Shellet vinner. Importeres for sideeffekten, av playwright.config.ts og Cucumber-testene.
dotenv.config({
    path: [".env.local", ".env"].map((fil) => path.join(__dirname, "..", fil)),
    quiet: true,
});
