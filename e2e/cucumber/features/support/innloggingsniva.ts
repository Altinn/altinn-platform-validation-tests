import { After, defineParameterType } from "@cucumber/cucumber";
import { request } from "@playwright/test";
import { ApiClient } from "felles/clients";
import { miljoer, MiljoNavn } from "felles/config/miljoer";
import { slettInstansMedToken } from "felles/helpers/instanser";
import { altinnToken } from "felles/helpers/sesjonsdata";
import { AppPom, Instans } from "felles/pages/apps/app";

import { AltinnWorld, SPRAK } from "./world";

/** Appene stegene kan nevne, etter innloggingsnivået de krever. */
export const NIVAAPPER = [
    "en app som krever nivå 0",
    "en app som krever nivå 3",
    "en app som krever nivå 4",
    "en app for selvidentifiserte som krever nivå 3",
] as const;

export type NivaApp = (typeof NIVAAPPER)[number];

defineParameterType({
    name: "app",
    regexp: new RegExp(NIVAAPPER.join("|")),
    transformer: (navn: string) => navn as NivaApp,
});

// Scenariene om innloggingsnivå kjører bare i tt02, og appene under er valgt der.
const MILJO: MiljoNavn = "tt02";

/**
 * Appene fra ttd bak hver av dem, i tt02. Nivået er det minste policyen til appen krever
 * (`urn:altinn:minimum-authenticationlevel`), og selvidentifiserte kommer bare inn i en app der
 * policyen gir rollen `seln` rettigheter. Policyen står i
 * `{platform}/resourceregistry/api/v1/resource/app_ttd_<app>/policy`. Alle appene oppretter en
 * instans når de åpnes.
 *
 * Appene i altinn-tests#539, appmednivaa0 (nivå 0) og felttest-for-arbeidsflate (nivå 4), er ikke
 * deployet i tt02 i desember 2026, og svarer 418. De to slipper også inn selvidentifiserte.
 */
const APPER: Record<NivaApp, { id: string; visningsnavn: string }> = {
    "en app som krever nivå 0": { id: "frontend-test", visningsnavn: "frontend-test" },
    "en app som krever nivå 3": { id: "apps-test", visningsnavn: "test applikasjon (enkel)" },
    "en app som krever nivå 4": {
        id: "privatperson-altinn3app-a3",
        visningsnavn: "Altinn 3 skjema med tilgangspakker for private personer",
    },
    "en app for selvidentifiserte som krever nivå 3": { id: "dp-nivaa-dag1", visningsnavn: "dp-nivaa-dag1" },
};

type Tilstand = {
    // Appen brukeren sist gikk til, som stegene om "appen" gjelder.
    app?: AppPom;
    instanser: { app: string; instans: Instans; token: string }[];
};

// Ligger her og ikke i AltinnWorld, så world.ts bare har det alle scenariene trenger.
const tilstander = new WeakMap<AltinnWorld, Tilstand>();

function tilstand(world: AltinnWorld): Tilstand {
    let t = tilstander.get(world);
    if (!t) {
        t = { instanser: [] };
        tilstander.set(world, t);
    }
    return t;
}

function miljo(world: AltinnWorld): MiljoNavn {
    return world.parameters.miljo as MiljoNavn;
}

/** Appen bak `navn`, som blir appen stegene om "appen" gjelder. */
export function velgApp(world: AltinnWorld, navn: NivaApp): AppPom {
    if (miljo(world) !== MILJO) {
        throw new Error(`Appene i features/support/innloggingsniva.ts er valgt for ${MILJO}, ikke ${miljo(world)}.`);
    }

    const pom = new AppPom(world.page, miljoer[MILJO].urler.apps, APPER[navn], SPRAK);
    tilstand(world).app = pom;
    return pom;
}

/** Appen brukeren sist gikk til. */
export function gjeldendeApp(world: AltinnWorld): AppPom {
    const { app } = tilstand(world);
    if (!app) {
        throw new Error("Steget trenger å vite hvilken app brukeren er i; gå til en app først.");
    }
    return app;
}

/**
 * Husker instansen `app` står på, med tokenet til brukeren, så den slettes etter scenariet.
 * Tokenet leses nå, siden cookien er borte når en app har sendt brukeren tilbake til ID-porten.
 */
export async function huskInstansen(world: AltinnWorld, app: AppPom) {
    tilstand(world).instanser.push({ app: app.id, instans: app.aktivInstans(), token: await altinnToken(world.page) });
}

// Trenger ikke nettleserkonteksten, så det gjør ikke noe om den er lukket først.
After(async function (this: AltinnWorld) {
    const { instanser } = tilstand(this);
    if (instanser.length === 0) {
        return;
    }

    const kontekst = await request.newContext();
    try {
        const api = new ApiClient(kontekst, miljoer[miljo(this)].urler);
        for (const { app, instans, token } of instanser) {
            await slettInstansMedToken(api, token, app, instans);
            this.log(`Slettet instans ${instans.partyId}/${instans.guid} i ${app}`);
        }
    } finally {
        await kontekst.dispose();
    }
});
