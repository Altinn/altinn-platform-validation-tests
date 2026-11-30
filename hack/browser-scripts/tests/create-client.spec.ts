import { test } from "@playwright/test";

import { tenor } from "../config";
import { saveKey } from "../keys";
import { ClientKeysPom } from "../pages/client-keys";
import { LoginPom } from "../pages/login";
import { NewMaskinportenClientPom } from "../pages/new-maskinporten-client";

test("creates a Maskinporten client with a generated key", async ({ page }) => {
    await new LoginPom(page).login(tenor.pid, tenor.orgnr);

    const clientId = await new NewMaskinportenClientPom(page).create({
        name: "Nøkkelrotasjon",
        description: "Øvingsklient for nøkkelrotasjon",
        tokenLifetimeSeconds: 120,
        scopes: ["altinn:authentication/systemregister.write", "altinn:authorization/authorize"],
    });

    const keys = new ClientKeysPom(page);
    await keys.goto(clientId);
    const key = await keys.addGeneratedKey();

    console.log(`Client ${clientId}, kid ${key.kid}, expires ${key.expires}`);
    console.log(saveKey({ orgnr: tenor.orgnr, dagligLeder: tenor.pid, clientId }, key));
});
