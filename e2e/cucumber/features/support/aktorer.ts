import { After, defineParameterType } from "@cucumber/cucumber";
import { APIRequestContext, request } from "@playwright/test";
import { ApiClient } from "felles/clients";
import { ProfileSettingPreference } from "felles/clients/profil/users";
import { miljoer, MiljoNavn } from "felles/config/miljoer";
import { fjernNyeFavoritter, hentFavoritter } from "felles/helpers/favoritter";
import { gjenopprettProfilinnstillinger, hentProfilinnstillinger } from "felles/helpers/profil";
import { altinnToken } from "felles/helpers/sesjonsdata";
import { Virksomhet } from "felles/pages/arbeidsflate/aktorer";

import { AltinnWorld } from "./world";

/**
 * Aktørene stegene kan nevne som {aktor} når et tidligere steg har valgt dem. "meg selv" er
 * testbrukeren. De lengste står først, så "virksomheten" ikke tar slutten av en lengre.
 */
const AKTORER = ["den forhåndsvalgte virksomheten", "virksomheten", "underenheten", "favoritten", "meg selv"] as const;

export type Aktor = (typeof AKTORER)[number];

defineParameterType({
    name: "aktor",
    regexp: new RegExp(AKTORER.join("|")),
    transformer: (navn: string) => navn as Aktor,
});

/** Det et scenario om aktører husker mellom stegene. */
type Tilstand = {
    api: ApiClient;
    kontekst: APIRequestContext;
    // Virksomhetene stegene har valgt, satt som forhåndsvalgt eller lagt til som favoritter.
    valgte: Partial<Record<Exclude<Aktor, "meg selv">, Virksomhet>>;
    favoritter: Virksomhet[];
    // Profilinnstillingene og favorittene før scenariet endret dem, og tokenet de settes tilbake med.
    utgangspunkt?: { token: string; innstillinger: ProfileSettingPreference; favoritter: string[] };
};

const tilstander = new WeakMap<AltinnWorld, Tilstand>();

/** Tilstanden til scenariet, med en API-klient mot miljøet profilen har valgt. */
export async function tilstand(world: AltinnWorld): Promise<Tilstand> {
    let funnet = tilstander.get(world);
    if (!funnet) {
        const kontekst = await request.newContext();
        const { urler } = miljoer[world.parameters.miljo as MiljoNavn];
        funnet = { api: new ApiClient(kontekst, urler), kontekst, valgte: {}, favoritter: [] };
        tilstander.set(world, funnet);
    }
    return funnet;
}

/**
 * Leser profilinnstillingene og favorittene til testbrukeren før et steg endrer dem, så de kan
 * settes tilbake etter scenariet. Brukeren må være innlogget. Leses bare første gang.
 */
export async function husk(world: AltinnWorld) {
    const funnet = await tilstand(world);
    if (funnet.utgangspunkt) {
        return;
    }
    const token = await altinnToken(world.page);
    funnet.utgangspunkt = {
        token,
        innstillinger: await hentProfilinnstillinger(funnet.api, token),
        favoritter: await hentFavoritter(funnet.api, token),
    };
}

/** Tar vare på tokenet fra en ny innlogging, så profilen settes tilbake med et token som gjelder. */
export async function nyttToken(world: AltinnWorld) {
    const funnet = await tilstand(world);
    if (funnet.utgangspunkt) {
        funnet.utgangspunkt.token = await altinnToken(world.page);
    }
}

// Setter den forhåndsvalgte aktøren og favorittene tilbake til slik de var, også når scenariet
// feilet. Feiler tilbakestillingen, feiler scenariet, så det ikke blir liggende igjen uten at
// noen ser det.
After(async function (this: AltinnWorld) {
    const funnet = tilstander.get(this);
    if (!funnet) {
        return;
    }
    tilstander.delete(this);

    try {
        if (funnet.utgangspunkt) {
            const { token, innstillinger, favoritter } = funnet.utgangspunkt;
            await gjenopprettProfilinnstillinger(funnet.api, token, innstillinger);
            await fjernNyeFavoritter(funnet.api, token, favoritter);
        }
    } finally {
        await funnet.kontekst.dispose();
    }
});
