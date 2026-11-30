Kjør `npm install` og så `npx playwright test add-key` for å legge en ny nøkkel til klienten i `config.ts`, eller `npx playwright test create-client` for å opprette en ny klient med nøkkel.
Den private nøkkelen havner i `keys/<klient-id>_<kid>.pem`, og virksomhet, daglig leder, klient-ID, kid og utløpsdato skrives til `clients.json`.
