import { APIRequestContext, APIResponse } from "@playwright/test";

// Portert fra K6/clients/profil/users/users.js, med bare det testene bruker.
// Klienten henter ikke token selv; den tas imot per kall, så testen bestemmer hvem som kaller.
export class UsersClient {
    private readonly path: string;

    constructor(
        private readonly request: APIRequestContext,
        platformUrl: string,
    ) {
        this.path = `${platformUrl}/profile/api/v1/users`;
    }

    /**
     * Profilen til brukeren tokenet tilhører. Svarer 200 med {@link UserProfile}.
     *
     * GET /profile/api/v1/users/current
     */
    GetCurrentUser(token: string): Promise<APIResponse> {
        return this.request.get(`${this.path}/current`, {
            headers: { Authorization: `Bearer ${token}` },
        });
    }

    /**
     * Erstatter profilinnstillingene til brukeren tokenet tilhører, også dem som er utelatt.
     * Svarer 200 med {@link ProfileSettingPreference}.
     *
     * PUT /profile/api/v1/users/current/profilesettings
     */
    UpdateProfileSettings(token: string, request: ProfileSettingPutRequest): Promise<APIResponse> {
        return this.request.put(`${this.path}/current/profilesettings`, {
            headers: { Authorization: `Bearer ${token}` },
            data: request,
        });
    }
}

/** Det testene leser av UserProfile. Personopplysningene kommer fra Folkeregisteret via Register. */
export type UserProfile = {
    party?: {
        person?: {
            // Postadressen med postnummer og poststed, for eksempel "Teatergaten 50 5010 BERGEN".
            mailingAddress?: string | null;
        } | null;
    } | null;
    profileSettingPreference?: ProfileSettingPreference | null;
};

/** Språkene i Profil. */
export type Language = "Nb" | "En" | "Nn";

/** Innstillingene brukeren har valgt i profilen. `language` er språkkoden med små bokstaver, som "nb". */
export type ProfileSettingPreference = {
    language?: string | null;
    preSelectedPartyId?: number;
    doNotPromptForParty?: boolean;
    // Aktøren brukeren står på etter innlogging.
    preselectedPartyUuid?: string | null;
    showClientUnits?: boolean;
    shouldShowSubEntities?: boolean;
    shouldShowDeletedEntities?: boolean;
};

/** Alle profilinnstillingene. `preselectedPartyUuid` blir null når den er utelatt. */
export type ProfileSettingPutRequest = {
    language: Language;
    preSelectedPartyId?: number;
    doNotPromptForParty: boolean;
    showClientUnits: boolean;
    shouldShowSubEntities: boolean;
    shouldShowDeletedEntities: boolean;
    preselectedPartyUuid?: string | null;
};
