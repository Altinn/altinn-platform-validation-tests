import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";

import { GeneratedKey } from "./pages/client-keys";

const KEYS_DIR = path.join(__dirname, "keys");
const CLIENTS_FILE = path.join(__dirname, "clients.json");

export type Client = {
    orgnr: string;
    /** Daglig leder who can log in to Sjølvbetjening and administer the client. */
    dagligLeder: string;
    clientId: string;
};

type ClientMetadata = Client & {
    keys: { kid: string; expires: string }[];
};

/**
 * Writes the private key as PEM, readable by the owner only, and records the key in
 * clients.json. Returns the PEM path, never the key.
 */
export function saveKey(client: Client, key: GeneratedKey): string {
    mkdirSync(KEYS_DIR, { recursive: true, mode: 0o700 });

    const file = path.join(KEYS_DIR, `${client.clientId}_${key.kid}.pem`);
    writeFileSync(file, `${key.privateKeyPem}\n`, { mode: 0o600 });

    const clients = readClients();
    let entry = clients.find((c) => c.clientId === client.clientId);
    if (!entry) {
        entry = { ...client, keys: [] };
        clients.push(entry);
    }
    entry.keys.push({ kid: key.kid, expires: key.expires });
    writeFileSync(CLIENTS_FILE, `${JSON.stringify(clients, null, 4)}\n`);

    return file;
}

function readClients(): ClientMetadata[] {
    try {
        return JSON.parse(readFileSync(CLIENTS_FILE, "utf8"));
    } catch (error) {
        if ((error as NodeJS.ErrnoException).code === "ENOENT") {
            return [];
        }
        throw error;
    }
}
