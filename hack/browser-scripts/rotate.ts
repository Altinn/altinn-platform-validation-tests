import { readFileSync } from "node:fs";
import path from "node:path";

import { CLIENTS_FILE, ClientMetadata, pemPath, readClients } from "./keys";
import { run, sealAndApply } from "./kube";

/**
 * Adds a key in Sjølvbetjening with Playwright, seals it with kubeseal and applies it
 * to the cluster, then does the same for clients.json. Run with `npm run rotate`, or
 * `npm run rotate -- create-client` to create the client first.
 * Needs kubeseal and kubectl on PATH, and access to the k6tests-cluster context.
 */

const CLIENTS_SECRET = { name: "maskinporten-clients", namespace: "testudo" };

const spec = process.argv[2] === "create-client" ? "create-client" : "add-key";

const before = readClients();
run(process.execPath, [path.join(__dirname, "node_modules", "@playwright", "test", "cli.js"), "test", spec]);
const { client, kid } = addedKey(before, readClients());

sealAndApply(client.secret, {
    MASKINPORTEN_KID: Buffer.from(kid),
    MASKINPORTEN_CLIENT_ID: Buffer.from(client.clientId),
    MASKINPORTEN_CLIENT_PEM: readFileSync(pemPath(client.clientId, kid)),
});
sealAndApply(CLIENTS_SECRET, { "clients.json": readFileSync(CLIENTS_FILE) });

/** The one key Playwright added, found by comparing clients.json before and after. */
function addedKey(before: ClientMetadata[], after: ClientMetadata[]) {
    const known = new Set(before.flatMap((c) => c.keys.map((k) => k.kid)));
    const added = after.flatMap((client) =>
        client.keys.filter((k) => !known.has(k.kid)).map((k) => ({ client, kid: k.kid })),
    );
    if (added.length !== 1) {
        throw new Error(`Expected Playwright to add one key to clients.json, found ${added.length}`);
    }
    return added[0];
}
