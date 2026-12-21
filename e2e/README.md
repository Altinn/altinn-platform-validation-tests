# Ende-til-ende-tester av Altinn-flatene

Tre npm-arbeidsområder med én `package.json` og én `package-lock.json` her:

- [`playwright/`](playwright/README.md): Playwright-testene, som kjører på en tidsplan i
  Kubernetes.
- [`cucumber/`](cucumber/README.md): scenarier i Gherkin, kjørt med Cucumber.
- [`felles/`](felles/README.md): page objectene, miljøene, testbrukerne og API-klientene
  som de to deler.

Playwright nekter å bli lastet to ganger i samme prosess. npm installerer derfor én kopi
av den her, i `node_modules`, for alle tre.

```bash
npm install                 # her, aldri i et av arbeidsområdene
npm run validate            # lint og typesjekk av alle tre
```

ESLint-oppsettet i `eslint.config.ts` gjelder alle tre.
