import { ApiClient } from "../clients";
import { Language, ProfileSettingPreference, UserProfile } from "../clients/profil/users";
import { expect } from "./expect";

/** Postadressen Profil har for brukeren `token` tilhører, slik profilsiden skal vise den. */
export async function hentPostadresse(api: ApiClient, token: string): Promise<string> {
    const response = await api.profil.users.GetCurrentUser(token);
    expect(response.ok(), `Henting av profilen: ${response.status()} ${await response.text()}`).toBe(true);

    const profil: UserProfile = await response.json();
    const adresse = profil.party?.person?.mailingAddress;
    expect(adresse, "Profil har en postadresse for brukeren").toBeTruthy();
    return adresse!;
}

/** Profilinnstillingene til brukeren `token` tilhører, blant dem den forhåndsvalgte aktøren. */
export async function hentProfilinnstillinger(api: ApiClient, token: string): Promise<ProfileSettingPreference> {
    const response = await api.profil.users.GetCurrentUser(token);
    expect(response.ok(), `Henting av profilen: ${response.status()} ${await response.text()}`).toBe(true);

    const profil: UserProfile = await response.json();
    expect(profil.profileSettingPreference, "Profil har innstillinger for brukeren").toBeTruthy();
    return profil.profileSettingPreference!;
}

// GET gir språket som språkkoden, PUT tar det som enumen.
const SPRAK: Record<string, Language> = { nb: "Nb", nn: "Nn", en: "En" };

/**
 * Setter profilinnstillingene tilbake til `opprinnelige`, slik {@link hentProfilinnstillinger}
 * leste dem før testen endret dem. PUT erstatter alle innstillingene, så alle sendes med, også
 * den forhåndsvalgte aktøren, som blir borte hvis den ikke var der fra før.
 */
export async function gjenopprettProfilinnstillinger(api: ApiClient, token: string, opprinnelige: ProfileSettingPreference) {
    const { language, doNotPromptForParty, preselectedPartyUuid, showClientUnits, shouldShowSubEntities, shouldShowDeletedEntities } = opprinnelige;
    const sprak = SPRAK[language?.toLowerCase() ?? ""];
    if (
        !sprak || doNotPromptForParty === undefined || showClientUnits === undefined ||
        shouldShowSubEntities === undefined || shouldShowDeletedEntities === undefined
    ) {
        throw new Error(`Profilinnstillingene mangler noe, og kan ikke settes tilbake: ${JSON.stringify(opprinnelige)}`);
    }

    const response = await api.profil.users.UpdateProfileSettings(token, {
        language: sprak,
        doNotPromptForParty,
        preselectedPartyUuid: preselectedPartyUuid ?? null,
        showClientUnits,
        shouldShowSubEntities,
        shouldShowDeletedEntities,
    });
    expect(response.ok(), `Tilbakestilling av profilinnstillingene: ${response.status()} ${await response.text()}`).toBe(true);

    const lagret: ProfileSettingPreference = await response.json();
    expect(lagret.preselectedPartyUuid ?? null, "Den forhåndsvalgte aktøren er satt tilbake").toBe(preselectedPartyUuid ?? null);
}
