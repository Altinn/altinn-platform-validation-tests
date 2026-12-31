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

type App = { id: string; visningsnavn: string };

// De samme i begge miljøene.
const NIVAA_3: App = { id: "apps-test", visningsnavn: "test applikasjon (enkel)" };
const NIVAA_4: App = {
    id: "privatperson-altinn3app-a3",
    visningsnavn: "Altinn 3 skjema med tilgangspakker for private personer",
};

/**
 * Appene fra ttd bak hver av dem, per miljø. Nivået er det minste policyen til appen krever
 * (`urn:altinn:minimum-authenticationlevel`), og selvidentifiserte kommer bare inn i en app der
 * policyen gir rollen `seln` rettigheter. Policyen står i
 * `{platform}/resourceregistry/api/v1/resource/app_ttd_<app>/policy`. Alle appene oppretter en
 * instans når de åpnes.
 *
 * Appene i altinn-tests#539, appmednivaa0 (nivå 0) og felttest-for-arbeidsflate (nivå 4), er ikke
 * deployet i noen av miljøene i desember 2026, og svarer 418. De to slipper også inn
 * selvidentifiserte.
 */
const APPER: Partial<Record<MiljoNavn, Partial<Record<NivaApp, App>>>> = {
    at23: {
        "en app som krever nivå 0": { id: "test-innlogging-app-ny", visningsnavn: "test-innlogging-app-ny" },
        "en app som krever nivå 3": NIVAA_3,
        "en app som krever nivå 4": NIVAA_4,
        // Ingen app i at23 slipper inn selvidentifiserte og krever mer enn nivå 0 (desember 2026).
    },
    tt02: {
        "en app som krever nivå 0": { id: "frontend-test", visningsnavn: "frontend-test" },
        "en app som krever nivå 3": NIVAA_3,
        "en app som krever nivå 4": NIVAA_4,
        "en app for selvidentifiserte som krever nivå 3": { id: "dp-nivaa-dag1", visningsnavn: "dp-nivaa-dag1" },
    },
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
    const app = APPER[miljo(world)]?.[navn];
    if (!app) {
        throw new Error(`features/support/innloggingsniva.ts har ikke «${navn}» i ${miljo(world)}.`);
    }

    const pom = new AppPom(world.page, miljoer[miljo(world)].urler.apps, app, SPRAK);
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
