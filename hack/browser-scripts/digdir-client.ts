import { createSign, randomUUID } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";

import { parse } from "yaml";

import { sealAndApply } from "./kube";

/**
 * Lists the Maskinporten clients the master client (selfservice) can see, with their
 * keys and when they expire, writes them to digdirclient.json and seals that into
 * testudo/digdirclient. Run with `npm run digdir-client`.
 *
 * The master client is read like testudo does: SELFSERVICE_MASKINPORTEN_CLIENT_ID,
 * SELFSERVICE_MASKINPORTEN_KID and SELFSERVICE_MASKINPORTEN_CLIENT_PEM, or the
 * selfservice section of ~/.testudo.yaml.
 */

const TOKEN_URL = "https://test.maskinporten.no/token";
const SELFSERVICE_API = "https://api.test.samarbeid.digdir.no/api/v1";
const SCOPE = "idporten:dcr.read";
const OUTPUT_FILE = path.join(__dirname, "digdirclient.json");
const SECRET = { name: "digdirclient", namespace: "testudo" };

type MasterClient = { clientId: string; kid: string; pem: string };
type ClientResponse = { client_id: string; client_name: string; client_orgno: string };
type JsonWebKey = { kid: string; exp?: number };

async function main() {
    const token = await getToken(masterClient());
    const clients = await get<ClientResponse[]>(token, "/clients");

    const digdirClients = [];
    for (const client of clients) {
        const jwks = await get<{ keys: JsonWebKey[] }>(token, `/clients/${client.client_id}/jwks`);
        digdirClients.push({
            clientId: client.client_id,
            clientName: client.client_name,
            orgnr: client.client_orgno,
            keys: jwks.keys.map((key) => ({
                kid: key.kid,
                expires: key.exp ? new Date(key.exp * 1000).toISOString().slice(0, 10) : null,
            })),
        });
    }

    writeFileSync(OUTPUT_FILE, `${JSON.stringify(digdirClients, null, 4)}\n`);
    console.log(`Wrote ${digdirClients.length} clients to ${OUTPUT_FILE}`);

    sealAndApply(SECRET, { "digdirclient.json": readFileSync(OUTPUT_FILE) });
}

main().catch((error) => {
    console.error(error.message);
    process.exit(1);
});

function masterClient(): MasterClient {
    const env = process.env;
    if (env.SELFSERVICE_MASKINPORTEN_CLIENT_ID) {
        return {
            clientId: env.SELFSERVICE_MASKINPORTEN_CLIENT_ID,
            kid: required(env.SELFSERVICE_MASKINPORTEN_KID, "SELFSERVICE_MASKINPORTEN_KID"),
            pem: required(env.SELFSERVICE_MASKINPORTEN_CLIENT_PEM, "SELFSERVICE_MASKINPORTEN_CLIENT_PEM"),
        };
    }
    const selfservice = parse(readFileSync(path.join(os.homedir(), ".testudo.yaml"), "utf8"))?.selfservice ?? {};
    return {
        clientId: required(selfservice.MASKINPORTEN_CLIENT_ID, "selfservice.MASKINPORTEN_CLIENT_ID"),
        kid: required(selfservice.MASKINPORTEN_KID, "selfservice.MASKINPORTEN_KID"),
        pem: required(selfservice.MASKINPORTEN_CLIENT_PEM, "selfservice.MASKINPORTEN_CLIENT_PEM"),
    };
}

function required(value: string | undefined, name: string): string {
    if (!value) {
        throw new Error(`${name} is not set`);
    }
    return value;
}

/** JWT grant: https://docs.digdir.no/docs/Maskinporten/maskinporten_protocol_jwtgrant */
async function getToken(master: MasterClient): Promise<string> {
    const now = Math.floor(Date.now() / 1000);
    const base64url = (value: object) => Buffer.from(JSON.stringify(value)).toString("base64url");
    const unsigned = `${base64url({ alg: "RS256", kid: master.kid })}.${base64url({
        aud: TOKEN_URL,
        iss: master.clientId,
        scope: SCOPE,
        iat: now,
        exp: now + 100,
        jti: randomUUID(),
    })}`;
    const signature = createSign("RSA-SHA256").update(unsigned).sign(master.pem).toString("base64url");

    const response = await fetch(TOKEN_URL, {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: new URLSearchParams({
            grant_type: "urn:ietf:params:oauth:grant-type:jwt-bearer",
            assertion: `${unsigned}.${signature}`,
        }),
    });
    const body = await response.json();
    if (!response.ok) {
        throw new Error(`Maskinporten responded with ${response.status}: ${body.error} ${body.error_description ?? ""}`);
    }
    return body.access_token;
}

async function get<T>(token: string, apiPath: string): Promise<T> {
    const response = await fetch(`${SELFSERVICE_API}${apiPath}`, {
        headers: { Authorization: `Bearer ${token}`, Accept: "application/json" },
    });
    if (!response.ok) {
        throw new Error(`Self-service API responded with ${response.status} on ${apiPath}: ${await response.text()}`);
    }
    return response.json() as Promise<T>;
}
