import { ApiClient } from "../clients";
import { Connection } from "../clients/access-management-bff/types";
import { expect } from "./expect";

/** Party UUID-en til rettighetshaveren `navn` hos `fra`, slått opp i BFF-en til Tilgangsstyring. */
export async function rettighetshaverUuid(api: ApiClient, token: string, fra: string, navn: string): Promise<string> {
    const response = await api.accessManagementBff.connection.GetRightholders(token, { party: fra, from: fra });
    expect(response.ok(), `Henting av rettighetshavere hos ${fra}: ${response.status()}`).toBe(true);

    const rettighetshavere: Connection[] = await response.json();
    const treff = rettighetshavere.find((r) => r.party.name.toUpperCase() === navn.toUpperCase());
    expect(treff, `${navn} er rettighetshaver hos ${fra}`).toBeDefined();
    return treff!.party.id;
}

/**
 * Fjerner rettighetshaveren `navn` hos `fra`, med alt `fra` har gitt: tilgangspakker,
 * enkelttjenester og skjemaer delt fra innboksen. `token` er tokenet til `fra`.
 */
export async function fjernRettighetshaver(api: ApiClient, token: string, fra: string, navn: string) {
    const til = await rettighetshaverUuid(api, token, fra, navn);
    const response = await api.accessManagementBff.connection.RevokeRightHolder(token, { party: fra, from: fra, to: til });
    expect(response.ok(), `Sletting av bruker ${til} hos ${fra}: ${response.status()}`).toBe(true);
}
