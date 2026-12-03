import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";

import { GeneratedKey } from "./pages/client-keys";

const KEYS_DIR = path.join(__dirname, "keys");
export const CLIENTS_FILE = path.join(__dirname, "clients.json");

export type Client = {
    orgnr: string;
    /** Daglig leder who can log in to Sjølvbetjening and administer the client. */
    dagligLeder: string;
    clientId: string;
    /** Namespace of the client's secret in the cluster. */
    namespace: string;
};

export type ClientMetadata = {
    orgnr: string;
    dagligLeder: string;
    clientId: string;
    /** The secret in the cluster the client's key is injected into. */
    secret: { name: string; namespace: string };
    keys: { kid: string; expires: string }[];
};

export function pemPath(clientId: string, kid: string): string {
    return path.join(KEYS_DIR, `${clientId}_${kid}.pem`);
}

/**
 * Writes the private key as PEM, readable by the owner only, and records the key in
 * clients.json. Returns the PEM path, never the key.
 */
export function saveKey(client: Client, key: GeneratedKey): string {
    mkdirSync(KEYS_DIR, { recursive: true, mode: 0o700 });

    const file = pemPath(client.clientId, key.kid);
    writeFileSync(file, `${key.privateKeyPem}\n`, { mode: 0o600 });

    const clients = readClients();
    const keys = clients.find((c) => c.clientId === client.clientId)?.keys ?? [];
    keys.push({ kid: key.kid, expires: key.expires });
    const entry: ClientMetadata = {
        orgnr: client.orgnr,
        dagligLeder: client.dagligLeder,
        clientId: client.clientId,
        // Our Maskinporten secrets are named <orgnr>-maskinporten-client.
        secret: { name: `${client.orgnr}-maskinporten-client`, namespace: client.namespace },
        keys,
    };
    const updated = [...clients.filter((c) => c.clientId !== client.clientId), entry];
    writeFileSync(CLIENTS_FILE, `${JSON.stringify(updated, null, 4)}\n`);

    return file;
}

export function readClients(): ClientMetadata[] {
    try {
        return JSON.parse(readFileSync(CLIENTS_FILE, "utf8"));
    } catch (error) {
        if ((error as NodeJS.ErrnoException).code === "ENOENT") {
            return [];
        }
        throw error;
    }
}
