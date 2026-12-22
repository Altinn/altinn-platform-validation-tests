import { test } from "@playwright/test";

import { tenor } from "../config";
import { saveKey } from "../keys";
import { ClientKeysPom } from "../pages/client-keys";
import { LoginPom } from "../pages/login";

test("adds a generated key to an existing Maskinporten client", async ({ page }) => {
    await new LoginPom(page).login(tenor.pid, tenor.orgnr);

    const keys = new ClientKeysPom(page);
    await keys.goto(tenor.clientId);
    const key = await keys.addGeneratedKey();

    console.log(`Client ${tenor.clientId}, kid ${key.kid}, expires ${key.expires}`);
    console.log(saveKey({ orgnr: tenor.orgnr, dagligLeder: tenor.pid, clientId: tenor.clientId, namespace: tenor.namespace }, key));
});
