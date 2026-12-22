import { mkdirSync, readFileSync, writeFileSync } from "fs";
import path from "path";

import { TestUser } from "../config/environment";

function lesTestbrukere(testdata: string, gruppe: string, miljo: string): TestUser[] {
    // TEST_DATA_PATH peker på en annen testdata-mappe, for eksempel fra kubernetes. Den leses
    // her og ikke ved import, så en verdi fra .env er lastet når den trengs.
    const fil = path.join(process.env.TEST_DATA_PATH ?? testdata, gruppe, `${miljo}.csv`);
    const [, ...rader] = readFileSync(fil, "utf8").trim().split(/\r?\n/);

    return rader.map((rad) => {
        const [pid, firstName, middleName, lastName] = rad.split(",");
        return {
            pid,
            firstName,
            middleName: middleName || undefined,
            lastName,
            get name() {
                return [this.firstName, this.middleName, this.lastName].filter(Boolean).join(" ");
            },
        };
    });
}

// Første ledige bruker i lista reserveres med en fil som bare kan opprettes én gang, så to tester
// som kjører samtidig aldri får samme bruker. Reservasjonen blir stående resten av kjøringen,
// så ingen bruker brukes to ganger, heller ikke av en retry.
function reserverTestbruker(
    brukere: TestUser[],
    katalog: string,
    testId: string,
    allerede: Set<string>,
): TestUser | undefined {
    mkdirSync(katalog, { recursive: true });

    for (const bruker of brukere.filter((b) => !allerede.has(b.pid))) {
        const fil = path.join(katalog, bruker.pid);
        try {
            writeFileSync(fil, testId, { flag: "wx" });
            return bruker;
        } catch {
            // Reservert av en annen test.
        }
    }

    return undefined;
}

/**
 * Reserverer testbrukere for én test. Reservasjonene gjelder på tvers av grupper, siden
 * de er per fødselsnummer, og frigis ikke før neste kjøring. `testdata` er mappa med listene,
 * for tester som har sine egne.
 */
export class Testbrukere {
    private readonly reservert = new Set<string>();

    constructor(
        private readonly miljo: string,
        private readonly katalog: string,
        private readonly testId: string,
        private readonly testdata = path.join(__dirname, "..", "testdata"),
    ) {}

    // Brukerne stokkes, så testene ikke bruker de samme brukerne kjøring etter kjøring.
    reserver(gruppe: string, antall: number): TestUser[] {
        const brukere = lesTestbrukere(this.testdata, gruppe, this.miljo).sort(() => Math.random() - 0.5);

        return Array.from({ length: antall }, () => {
            const bruker = reserverTestbruker(brukere, this.katalog, this.testId, this.reservert);
            if (!bruker) {
                throw new Error(
                    `Fant ikke ${antall} ledige testbrukere i ${gruppe}/${this.miljo}.csv; ` +
                    `de ${brukere.length} er i bruk samtidig.`,
                );
            }
            this.reservert.add(bruker.pid);
            return bruker;
        });
    }
}
