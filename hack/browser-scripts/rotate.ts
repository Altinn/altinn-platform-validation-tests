import { spawnSync, SpawnSyncReturns } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";

import { CLIENTS_FILE, ClientMetadata, pemPath, readClients } from "./keys";

/**
 * Adds a key in Sjølvbetjening with Playwright, seals it with kubeseal and applies it
 * to the cluster, then does the same for clients.json. Run with `npm run rotate`, or
 * `npm run rotate -- create-client` to create the client first.
 * Needs kubeseal and kubectl on PATH, and access to the k6tests-cluster context.
 */

const CONTEXT = "k6tests-cluster";
const SEALING_CERT =
    "https://raw.githubusercontent.com/Altinn/altinn-platform/refs/heads/main/infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_public_cert.pem";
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

/** Seals the secret over stdin and applies it, so the unsealed secret never touches the disk. */
function sealAndApply(secret: { name: string; namespace: string }, data: Record<string, Buffer>) {
    const unsealed = JSON.stringify({
        apiVersion: "v1",
        kind: "Secret",
        metadata: secret,
        data: Object.fromEntries(Object.entries(data).map(([k, v]) => [k, v.toString("base64")])),
    });
    const sealed = pipe("kubeseal", ["--cert", SEALING_CERT, "--format", "yaml"], unsealed);
    process.stdout.write(pipe("kubectl", ["--context", CONTEXT, "apply", "-f", "-"], sealed));
}

/** Runs without a shell, so it works the same on Windows, macOS and Linux. */
function run(command: string, args: string[]) {
    check(command, spawnSync(command, args, { stdio: "inherit" }));
}

/** Like run, but writes input to stdin and returns stdout instead of printing it. */
function pipe(command: string, args: string[], input: string): string {
    const result = spawnSync(command, args, { input, encoding: "utf8", stdio: ["pipe", "pipe", "inherit"] });
    check(command, result);
    return result.stdout;
}

function check(command: string, result: SpawnSyncReturns<unknown>) {
    if (result.error) {
        throw new Error(`Could not run ${command}: ${result.error.message}`);
    }
    if (result.status !== 0) {
        throw new Error(`${command} exited with ${result.status}`);
    }
}
