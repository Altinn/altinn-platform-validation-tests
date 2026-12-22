import { After } from "@cucumber/cucumber";
import { request } from "@playwright/test";
import { ApiClient } from "felles/clients";
import { TestUser } from "felles/config/environment";
import { miljoer, MiljoNavn } from "felles/config/miljoer";
import { slettInstansMedToken } from "felles/helpers/instanser";
import { fjernRettighetshaver } from "felles/helpers/rettighetshavere";
import { aktivAktorUuid, altinnToken } from "felles/helpers/sesjonsdata";
import { Instans } from "felles/pages/apps/app";

import { AltinnWorld } from "./world";

/**
 * Det scenariene om skjema har laget: skjemaet de jobber med, og det som skal ryddes etterpå,
 * med tokenet til brukeren som laget det. Tokenet leses mens brukeren er logget inn, siden
 * nettleserkonteksten er lukket når oppryddingen kjører.
 */
type Skjema = {
    instans?: Instans;
    // Oppgaven og siden appen startet på, som "Task_1/Side1".
    forsteSide?: string;
    // Personen skjemaet er delt med.
    mottaker?: TestUser;

    instanser: { instans: Instans; token: string }[];
    rettighetshavere: { fra: string; navn: string; token: string }[];
};

const skjemaer = new WeakMap<AltinnWorld, Skjema>();

/** Skjemaet scenariet jobber med, og det som skal ryddes etter det. */
export function skjema(world: AltinnWorld): Skjema {
    let funnet = skjemaer.get(world);
    if (!funnet) {
        funnet = { instanser: [], rettighetshavere: [] };
        skjemaer.set(world, funnet);
    }
    return funnet;
}

/** Instansen appen står på, som scenariet jobber med fra nå, og som slettes etter scenariet. */
export async function nyInstans(world: AltinnWorld): Promise<Instans> {
    const instans = world.sider.app.aktivInstans();
    world.log(`Instans: ${instans.partyId}/${instans.guid}`);
    const funnet = skjema(world);
    funnet.instans = instans;
    funnet.instanser.push({ instans, token: await altinnToken(world.page) });
    return instans;
}

/**
 * `mottaker` får fullmakt fra aktøren brukeren står på, og fjernes som rettighetshaver etter
 * scenariet, med alt som er gitt. Kalles før fullmakten gis, så oppryddingen finner mottakeren
 * selv om scenariet feiler rett etterpå.
 */
export async function nyRettighetshaver(world: AltinnWorld, mottaker: TestUser) {
    const funnet = skjema(world);
    funnet.mottaker = mottaker;
    funnet.rettighetshavere.push({
        fra: await aktivAktorUuid(world.page),
        navn: mottaker.name,
        token: await altinnToken(world.page),
    });
}

/** Instansen scenariet jobber med, for stegene etter at den er opprettet. */
export function instans(world: AltinnWorld): Instans {
    const funnet = skjema(world).instans;
    if (!funnet) {
        throw new Error("Steget trenger et skjema; start et i appen først.");
    }
    return funnet;
}

/** Personen skjemaet er delt med, for stegene etter at det er delt. */
export function mottaker(world: AltinnWorld): TestUser {
    const funnet = skjema(world).mottaker;
    if (!funnet) {
        throw new Error("Steget trenger en person skjemaet er delt med; del det først.");
    }
    return funnet;
}

// Rydder med API-ene, som Playwright-testene. Alt prøves, og feilene samles, så en feil ikke
// lar resten bli liggende.
After(async function (this: AltinnWorld) {
    const funnet = skjemaer.get(this);
    skjemaer.delete(this);
    if (!funnet || (funnet.instanser.length === 0 && funnet.rettighetshavere.length === 0)) {
        return;
    }

    const kontekst = await request.newContext();
    const api = new ApiClient(kontekst, miljoer[this.parameters.miljo as MiljoNavn].urler);
    const feil: unknown[] = [];
    try {
        for (const { fra, navn, token } of funnet.rettighetshavere) {
            await fjernRettighetshaver(api, token, fra, navn).catch((e) => feil.push(e));
        }
        for (const { instans, token } of funnet.instanser) {
            await slettInstansMedToken(api, token, this.sider.app.id, instans).catch((e) => feil.push(e));
        }
    } finally {
        await kontekst.dispose();
    }

    if (feil.length > 0) {
        throw new AggregateError(feil, `Oppryddingen feilet: ${feil.map((e) => (e as Error).message).join("; ")}`);
    }
});
