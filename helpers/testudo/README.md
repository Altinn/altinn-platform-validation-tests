# testudo

testudo finds test persons and organizations for K6 tests. It searches
[Tenor](https://testdata.skatteetaten.no) (Skatteetaten's synthetic test data),
looks every hit up in Altinn Register for the environment you ask for, and
prints the ones that exist there as text, JSON or CSV. A person is its
document in Folkeregisteret and an organization its document in
Enhetsregisteret, as Tenor has them, with Tenor's names, and the party in
Register under `party`, with Register's names. How parties are related, such
as the daglig leder of an organization or a verge, is a role assigned from one
party to another, as Register has it, under `externalRoles`, see
[Roles between parties](#roles-between-parties). testudo adds no names of its
own. All identifiers under `party` (`partyUuid`, `partyId`, `user.userId`
and so on) come from Register, so a row works in that environment as it is.

Use it to make the CSV files that K6 tests read in `setup()` with
`fetchTestData()`. [K6/testdata/README.md](../../K6/testdata/README.md) has the
recipe for each file that is made with testudo today.

testudo also makes the Kubernetes manifests that run the K6 tests in the k6
cluster and starts them, see [k6 generate](#k6-generate) and
[k6 apply](#k6-apply), and runs the `run-all.js` of test folders, on your
machine or in the k6 cluster, with a summary of the results, see
[k6 run-all](#k6-run-all). `k6 generate`, `k6 apply`, [serve](#api) and
[notify playwright](#notify-playwright) are used in automation. The slim
build, which is the one to use on your own machine, leaves them out, and
`k6 run-all` with them, see [Download](#download). The server build, in the
testudo-server image, has only `serve` and `version`, see [API](#api).

- [Install](#install)
- [Configuration](#configuration)
- [How it picks parties](#how-it-picks-parties)
- [find persons](#find-persons)
- [find organizations](#find-organizations)
- [find roles](#find-roles)
- [Output](#output)
- [API](#api)
- [notify playwright](#notify-playwright)
- [Recipes for K6 setup](#recipes-for-k6-setup)
- [k6 generate](#k6-generate)
- [k6 apply](#k6-apply)
- [k6 run-all](#k6-run-all)
- [version](#version)
- [What testudo does not do](#what-testudo-does-not-do)
- [Development](#development)
- [Sources](#sources)

## Install

### Download

Every change to testudo on `main` is built for Linux, macOS and Windows (amd64
and arm64) and published as two releases:

- [testudo-slim-latest](https://github.com/Altinn/altinn-platform-validation-tests/releases/tag/testudo-slim-latest):
  the slim build, with only the commands for finding test data and `version`.
  Use this one on your own machine.
- [testudo-latest](https://github.com/Altinn/altinn-platform-validation-tests/releases/tag/testudo-latest):
  the full build, which also has the commands used in automation:
  [serve](#api), [notify playwright](#notify-playwright),
  [k6 generate](#k6-generate) and [k6 apply](#k6-apply).

They have no version number: the release notes name the commit they were built
from, and the next change replaces the files. `testudo version` shows the
variant (`slim` or `full`) and the commit of the binary you have.

```bash
gh release download testudo-slim-latest --repo Altinn/altinn-platform-validation-tests \
  --pattern testudo-linux-amd64 --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt
chmod +x testudo-linux-amd64
```

On macOS, check with `shasum -a 256 --check --ignore-missing checksums.txt`.
The files are named `testudo-<os>-<arch>` in both releases, for example
`testudo-darwin-arm64` for a Mac with Apple silicon and
`testudo-windows-amd64.exe`. Without `gh`, download them from
`https://github.com/Altinn/altinn-platform-validation-tests/releases/download/testudo-slim-latest/<file>`,
or from `testudo-latest` for the full build.

The macOS binaries are not signed. A file downloaded with a browser is
quarantined, and macOS refuses to run it; remove the quarantine with
`xattr -d com.apple.quarantine testudo-darwin-arm64`.

### Update warning

A binary from one of the releases tells you when a newer build of its release
is out. Before any command runs, it asks GitHub which commit the release's tag
points to now. If that is not the commit the binary was built from, it prints a
warning on stderr, with the `gh release download` command that gets the new
build, and then runs the command as usual:

```text
Warning: this testudo is not the latest testudo-slim-latest. The latest is built from 1a2b3c4 (2026-12-07); this one is built from 9f8e7d6 (2026-12-01).
Download the latest with: gh release download testudo-slim-latest --repo Altinn/altinn-platform-validation-tests --pattern testudo-linux-amd64 --clobber
```

- GitHub is asked at most once an hour. The answer is kept in a `testudo`
  folder in your user cache folder (`~/.cache` on Linux, `~/Library/Caches` on
  macOS, `%LocalAppData%` on Windows).
- If GitHub does not answer within two seconds, or answers with an error,
  there is no warning, and GitHub is not asked again for an hour.
- Shell completion does not check.
- Set `TESTUDO_NO_UPDATE_CHECK=1` to turn the check off.

Your own builds (`make build`, `make install`, `go install`, `go run`) are not
from a release, so they never check. `testudo version` shows the release a
binary is from.

### Build

You need Go 1.27 or newer. With an older Go, the `go` command downloads 1.27 by
itself.

```bash
cd helpers/testudo
make build          # bin/testudo, or bin/testudo.exe on Windows
make install        # installs testudo into GOBIN, so it runs from any folder
make build-all      # dist/ with binaries for Linux, macOS and Windows (amd64 and arm64)
```

These make the full build. Add `TAGS=slim` for the slim build, for example
`make install TAGS=slim`. `TAGS=server` makes the server build, with only
`serve` and `version`, which is only built into the testudo-server image and
has no release.

Or run it straight from the source:

```bash
go run . find persons --count 3 --env at23
```

Without make, the slim build is the Go build tag `slim`, as in
`go install -tags slim .`.

On Windows, run make from Git Bash. Install make with
`winget install ezwinports.make` if you do not have it. `make help` lists all
targets.

Flags always take two dashes, for example `--count 5` and `--help`. testudo has
no single-letter shorthands.

## Configuration

testudo reads keys and addresses from `~/.testudo.yaml`, or from the file you
give with `--config`. Do not commit the file. The extension of the file says
its format, and a file without one is read as YAML.

```yaml
MASKINPORTEN_CLIENT_ID: '...'
MASKINPORTEN_JWK: '{"kty":"RSA",...}'   # private key for the Maskinporten client that reads Tenor
TOKEN_GENERATOR_USERNAME: '...'         # test token generator, as in K6 and Playwright
TOKEN_GENERATOR_PASSWORD: '...'

at23:                                   # one section per environment: at22, at23, tt02, yt01
  API_BASE_URL: 'https://platform.at23.altinn.cloud'
  REGISTER_SUBSCRIPTION_KEY: '...'
```

| Key | Used for |
| --- | --- |
| `MASKINPORTEN_CLIENT_ID`, `MASKINPORTEN_JWK` | Token for Tenor, with the scope `skatteetaten:testnorge/testdata.read`. |
| `TOKEN_GENERATOR_USERNAME`, `TOKEN_GENERATOR_PASSWORD` | Platform access token for Register, from the test token generator. |
| `API_BASE_URL` | Register for the environment. |
| `REGISTER_SUBSCRIPTION_KEY` | APIM subscription key for Register. `<ENV>_REGISTER_SUBSCRIPTION_KEY` (for example `AT23_REGISTER_SUBSCRIPTION_KEY`) works too. |
| `ENV_NAME` | Optional. If it is set, it must match `--env`, so a value meant for one environment is not used for another. |

A value is taken from the environment variable with the same name first, then
from the section for `--env`, then from the top of the file. The same file can
therefore be used in CI, where the values come from secrets as environment
variables.

The whole file can also be given base64 encoded in the environment variable
`TESTUDO_CONFIG_BASE64`, for example where testudo runs in a container and gets
its configuration from a secret. It is read instead of `~/.testudo.yaml` when
`--config` is not given; a file given with `--config` wins. Line breaks in the
value are left out, so the wrapped output of `base64` works too:

```bash
export TESTUDO_CONFIG_BASE64="$(base64 -w 0 ~/.testudo.yaml)"
```

```powershell
$env:TESTUDO_CONFIG_BASE64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes("$HOME\.testudo.yaml"))
```

## How it picks parties

1. testudo searches Tenor with a KQL query built from your flags. Tenor returns
   random hits, so every run gives other persons and organizations.
2. It looks the hits up in Register for `--env`, 100 at a time, together with
   the person and the hovedenhet of each organization.
3. Hits that do not exist in Register, or whose person or hovedenhet does not,
   are replaced with new hits from Tenor, for up to five rounds.
4. It prints the result. Logs and warnings go to stderr and the data goes to
   stdout, so the output can be piped or written with `--out`.

If it cannot find as many as you asked for, it says so with a warning and
prints the ones it found.

`--env` defaults to `at23`. Always set it when you make test data, since
the identifiers differ between environments.

## find persons

Finds persons with personstatus bosatt who are 18 or older.

```bash
testudo find persons --count 3 --env at23 --name
```
```
Fetching 3 person(s) from Tenor with KQL: (personstatus:"bosatt") AND (foedselsdato:[* to 2008-11-05])
20850699713	SKYFRI KASJOTT
17926799320	SKAPENDE SVOGER
16810599867	LETT ESPRESSOMASKIN
```

| Flag | Default | Description |
| --- | --- | --- |
| `--count` | `1` | Number of persons, at most 1000. |
| `--env` | `at23` | Environment: `at22`, `at23`, `tt02` or `yt01`. |
| `--personstatus` | `bosatt` | The personstatus in Folkeregisteret: `bosatt`, or `doed` for persons who are dead instead, of any age, with a `dateOfDeath` in Register too. Cannot be used with `--kql`. |
| `--kql` | bosatt, 18 or older | Your own Tenor KQL for Folkeregisteret, for example `personstatus:"bosatt" AND sivilstand:"gift"`. |
| `--verge` | | Finds verges instead, see [Verges](#verges). Comma-separated roles, for example `nav-pensjon`. Cannot be used with `--kql` or `--personstatus`. |
| `--name` | | Prints the name next to the fødselsnummer in text output. |
| `--format`, `--columns`, `--out`, `--json` | | See [Output](#output). |

**CSV columns:**

A column is the path to its value in the JSON (see [Output](#output)).

| Column | Description |
| --- | --- |
| `party.personIdentifier` | Fødselsnummer. |
| `party.user.userId` | Altinn user id. With this column, persons without a user are left out. |
| `party.partyId` | Party id. |
| `party.partyUuid` | Party uuid. |
| `party.displayName`, `party.firstName`, `party.lastName` | Name, as Register has it. |
| `party.dateOfDeath` | Date of death in Register. With this column, persons who are alive are left out. |
| `externalRoles.role.identifier` | With `--verge`, the roles in `--verge`, for example `"skatteetaten-skatt,bank-representasjon-dagligbank"`, quoted since it has a comma. |
| `externalRoles.from.party.personIdentifier`, `externalRoles.from.party.displayName`, `externalRoles.from.party.user.userId`, `externalRoles.from.party.partyId`, `externalRoles.from.party.partyUuid` | With `--verge`, the person the verge has the roles for, from Register. Empty without `--verge`. |

The default is `party.personIdentifier,party.user.userId,party.partyId,party.partyUuid`.

### Verges

A verge has a vergemål or fremtidsfullmakt for another person. In
Folkeregisteret, what the verge may do for that person is a list of pairs of
tjenestevirksomhet and tjenesteoppgave, for example `nav` and `pensjon`. Access
Management imports each pair as a role from Sivilrettsforvaltningen (source
`cra` in Register), assigned from the person to the verge, for example
`urn:altinn:external-role:cra:nav-pensjon`. `--verge` takes those role
identifiers; `--help` lists all 45.

```bash
testudo find persons --verge nav-pensjon --count 3 --env tt02 --name
```
```
Fetching 3 verge(s) with nav-pensjon from Tenor through the persons with a vergemål, with KQL: (vergeTjenestevirksomhet:"nav") AND (vergeTjenesteoppgave:"pensjon")
06926197132	KONTANT TRE	21856199212	VARM KANIN
12856599416	TALEFØR FLEKK	03886298365	VEIK HARPE
03886499190	AKUSTISK NØKKEL	03876299673	AUTORISERT STOL
```

Each line is the verge, then the person the verge has the roles for. Tenor can
search for persons by the pairs, but has no field for the verge, so testudo
reads the verge from the person's `vergemaalEllerFremtidsfullmakt`. It keeps a
vergemål that is current (`erGjeldende`), where the verge has a fødselsnummer
or D-nummer (some have only a name and date of birth) and all the roles in
`--verge`. Each verge comes once, with one person, and both must exist in
Register. With `--json`, the verge has a role in `externalRoles` for each role
in `--verge`, from the person, which has its document in Folkeregisteret
(with the kind of vergemål in `vergemaalEllerFremtidsfullmakt`) and its party.
The verge has only its party if the verge is not in Folkeregisteret in Tenor.

```json
[
  {
    "identifikasjonsnummer": [{ "foedselsEllerDNummer": "06926197132", "…": "…" }],
    "…": "…",
    "party": { "personIdentifier": "06926197132", "partyUuid": "…", "…": "…" },
    "externalRoles": [
      {
        "role": { "source": "cra", "identifier": "nav-pensjon", "urn": "urn:altinn:external-role:cra:nav-pensjon" },
        "from": {
          "vergemaalEllerFremtidsfullmakt": [{ "vergemaaltype": "voksen", "…": "…" }],
          "…": "…",
          "party": { "personIdentifier": "21856199212", "partyUuid": "…", "…": "…" }
        }
      }
    ]
  }
]
```

testudo does not check that Access Management has imported the roles; it
assumes Access Management follows Folkeregisteret.

## find organizations

Finds organizations together with a person in the organization. By default the
person is the leader: the daglig leder, the innehaver of an `ENK`, the
styreleder of a `BRL` or `ESEK` that has no daglig leder, the bostyrer of a
`KBO` (konkursbo), or the bestyrende reder of a `PRE` (partsrederi). Some unit
types have no leader, for example `VPFO` (verdipapirfond); use
`--role kontaktperson` for them. In JSON and CSV the person is in
`externalRoles`: each role is assigned from the organization to the person.

```bash
testudo find organizations --count 3 --env at23
```
```
Fetching 3 organizations with the leader from Tenor with KQL: organisasjonsform.kode:"AS"
314082710	OPPRETTHOLDENDE OPPBLÅST TIGER AS	22824297901
314112652	USENSUELL OMKOMMEN TIGER AS	26909799529
314149203	OPPKLARENDE STERK TIGER AS	02888197306
-> 3 organizations
```

| Flag | Default | Description |
| --- | --- | --- |
| `--count` | `10` | Number of organizations, at most 1000. |
| `--env` | `at23` | Environment: `at22`, `at23`, `tt02` or `yt01`. |
| `--unit-type` | `AS`, or with `--role` every unit type that has the roles | Comma-separated organisasjonsformer, for example `AS`, `ENK`, `ESEK`, `BRL`, `NUF`, `KBO` or `PRE`. Any hovedenhet Access Management has roles from Enhetsregisteret for, and `ADOS`, whose units come with their hovedenhet, see [ADOS units](#ados-units). `--help` lists all 46. |
| `--role` | the leader | The person has this role in Enhetsregisteret instead, with its identifier in Register, for example `styreleder`, `styremedlem`, `kontaktperson`, `prokurist` or `bestyrende-reder`. `--help` lists all 25: the roles Access Management has given persons that persons also have in Tenor. Comma-separate several roles, for example `daglig-leder,styreleder`, to get one person who has them all; organizations without such a person are left out. Without `--unit-type`, organizations of every unit type that has the roles are searched, see [Roles without a unit type](#roles-without-a-unit-type). |
| `--exact-roles` | | The person has exactly the roles in `--role`, and no others in the organization. For example, `--role kontaktperson --exact-roles` gives a kontaktperson who is not also daglig leder or norsk representant. Every role the person holds in Tenor counts, also one that `--role` does not take; resigned roles do not. Needs `--role`. |
| `--rolleinnehaver` | | Finds organizations that are rolleinnehaver of the role in another enhet instead, see [Rolleinnehaver](#rolleinnehaver). The role is assigned from that enhet, which the `externalRoles.from…` columns describe. |
| `--subunits` | | Finds underenheter (`BEDR` and `AAFY`) instead, one per hovedenhet. The person is the hovedenhet's, since underenheter have no persons of their own. |
| `--min-subunits` | | Only organizations with at least this many underenheter. With `--subunits`, it applies to the hovedenheter. |
| `--organisasjonsnummer` | | Comma-separated organization numbers to fetch instead of searching. |
| `--format`, `--columns`, `--out`, `--json` | | See [Output](#output). |

`--unit-type`, `--organisasjonsnummer` and `--rolleinnehaver` cannot be
combined. `--subunits` and `--min-subunits` do not work with
`--organisasjonsnummer` or `--rolleinnehaver`, and `--count` does not work
with `--organisasjonsnummer`. `--subunits` does not work with
`--unit-type ADOS`.

### Roles without a unit type

Without `--unit-type`, `--role` searches organizations of every unit type
that has the roles, not only `AS`:

```bash
testudo find organizations --count 5 --env at23 --role kontaktperson --format csv \
  --columns organisasjonsnummer,organisasjonsform.kode,externalRoles[kontaktperson].to.party.personIdentifier
```

Tenor cannot search by role, so testudo searches the unit types where its
[table of roles](#development) has all the roles, such as `KBO` for
`bostyrer`, or `AS`, `NUF`, `FLI`, `ESEK` and others for `kontaktperson`. `ADOS`
is left out, since a person holds the roles in its hovedenhet, not in the
`ADOS` unit. The table is a sample, so a role that is rare in a unit type can be
missing there; choose the unit types with `--unit-type` to search them anyway.
When no unit type has all the roles, testudo says so, and `--unit-type` is
needed. Tenor picks organizations at random among all the unit types, so the
large ones, such as `AS`, come up most often.

The same goes for `--subunits` and `--min-subunits`: the hovedenheter have the
unit types that have the roles. Without `--role`, it is `AS`.

### Rolleinnehaver

`--rolleinnehaver` finds organizations that hold a role in Enhetsregisteret in
another enhet: the organization is the rolleinnehaver, and the role is
registered on the enhet. In Register the role is assigned from the enhet to
the organization, so the `externalRoles.from…` columns describe the enhet,
with its leader in `externalRoles.from.externalRoles`. The roles are the ones
Access Management has:

| Role | Code | Enheter searched |
| --- | --- | --- |
| `revisor`, `regnskapsforer`, `forretningsforer` | `REVI`, `REGN`, `FFØR` | Those with `revisorerOrgnr`, `regnskapsfoerereOrgnr` or `forretningsfoerereOrgnr`. |
| `revisoradressat`, `regnskapsforeradressat` | `READ`, `RFAD` | `BRL` and others. The rolleinnehaver is an underenhet, an office of the revisor or regnskapsfører, so the person is its hovedenhet's, in `externalRoles.to.externalRoles`. |
| `konkursdebitor`, `personlige-konkurs` | `KDEB`, `KENK` | `KBO`. The rolleinnehaver is the bankrupt organization: mostly an `AS` for `konkursdebitor`, and an `ENK` for `personlige-konkurs`. |
| `eierkommune` | `EIKM` | `KF`, `FKF`. |
| `kirkelig-fellesraad` | `KIRK` | `KIRK`. |
| `helseforetak` | `HLSE` | `SÆR`. |
| `organisasjonsledd-offentlig-sektor` | `ORGL` | `ORGL`. |
| `saerskilt-oppdelt-enhet` | `OPMV` | `OPMV`. |
| `stifter` | `STFT` | `ASA`, `AS`. A stifter can also be a person; `--role stifter` finds organizations with one. |

Tenor has no field on the rolleinnehaver that says which roles it holds, so
testudo searches the enheter the role is registered in and reads the
rolleinnehaver from their role groups. For the
roles without a field, it searches the unit types where a scan of Tenor found
the role. `hovedforetak` is left out: the holders are foreign companies (`UTLA`)
that seldom have a person in Tenor.

```bash
testudo find organizations --rolleinnehaver konkursdebitor --count 3 --env tt02 --format csv \
  --columns organisasjonsnummer,organisasjonsform.kode,externalRoles[konkursdebitor].from.organisasjonsnummer,externalRoles[konkursdebitor].from.organisasjonsform.kode
```
```
Fetching 3 konkursdebitor organizations with the leader from Tenor via the enheter the role is in (organisasjonsform.kode:"KBO")
organisasjonsnummer,organisasjonsform.kode,externalRoles[konkursdebitor].from.organisasjonsnummer,externalRoles[konkursdebitor].from.organisasjonsform.kode
312892677,AS,312741016,KBO
314151755,AS,312571188,KBO
314262158,AS,312403595,KBO
-> 3 organizations
```

### ADOS units

An `ADOS` (administrativ enhet - offentlig sektor) unit has no persons of its
own. In Enhetsregisteret it has the role `ADOS`, which points to the
organization it belongs to, often a `KOMM`. Register calls that role
`administrativ-enhet-offentlig-sektor`, and Access Management makes the
organization its parent, as for `BEDR` and `AAFY`, when the feature flag
`AccessManagement.Subunit.AdosInheritance` is on. testudo therefore treats an
`ADOS` unit as an underenhet: it has the role
`administrativ-enhet-offentlig-sektor` to the organization in the `ADOS` role,
which has the person. This also applies to `--organisasjonsnummer`.

**CSV columns:**

A column is the path to its value in the JSON (see [Output](#output)). The
organization's own columns are from its document in Enhetsregisteret, with
Tenor's names, and `party` is the organization in Register. `externalRoles`
are the roles testudo found the organization by, see
[Roles between parties](#roles-between-parties). Pick one with its identifier
in brackets, for example `externalRoles[daglig-leder].to.party.personIdentifier`.

| Column | Description |
| --- | --- |
| `organisasjonsnummer` | Organization number. |
| `navn` | Name. |
| `organisasjonsform.kode` | Organisasjonsform, for example `AS` or `BEDR`. |
| `party.partyId`, `party.partyUuid` | The organization's party id and party uuid. |
| `externalRoles.role.identifier` | The roles, for example `daglig-leder`, `innehaver`, `styreleder` or `bostyrer` for the person, `hovedenhet` for an underenhet, and the role in `--rolleinnehaver`. Several are comma-separated, for example `"daglig-leder,styreleder"`, quoted since it has a comma. |
| `externalRoles.to.party.personIdentifier` | The person's fødselsnummer. Empty for an underenhet, whose person is its hovedenhet's. |
| `externalRoles.to.party.user.userId`, `externalRoles.to.party.partyId`, `externalRoles.to.party.partyUuid` | The person's user id, party id and party uuid, or for an underenhet the hovedenhet's party id and party uuid. |
| `externalRoles.to.party.lastName` | The person's last name. |
| `externalRoles.to.organisasjonsnummer`, `externalRoles.to.navn`, `externalRoles.to.organisasjonsform.kode` | The hovedenhet of an underenhet. Empty for other organizations. |
| `externalRoles.to.externalRoles.role.identifier`, `externalRoles.to.externalRoles.to.party.personIdentifier`, `….user.userId`, `….partyId`, `….partyUuid`, `….lastName` | For an underenhet, the person's roles in the hovedenhet, and the person. Empty for other organizations. |
| `externalRoles.from.organisasjonsnummer`, `externalRoles.from.navn`, `externalRoles.from.organisasjonsform.kode`, `externalRoles.from.party.partyId`, `externalRoles.from.party.partyUuid` | With `--rolleinnehaver`, an enhet the organization holds the role in. It exists in Register too. Empty without `--rolleinnehaver`. |
| `externalRoles.from.externalRoles.role.identifier`, `externalRoles.from.externalRoles.to.party.personIdentifier`, `….user.userId`, `….partyId`, `….partyUuid` | With `--rolleinnehaver`, the leader of that enhet and the leader's role. testudo prefers an enhet with a leader, but a row that asks for these columns is left out when the enhet has none. |

The default is `organisasjonsnummer,navn,party.partyId,party.partyUuid`.

## find roles

Shows who has the roles in organizations in Enhetsregisteret: daglig leder,
the board, regnskapsfører, revisor, prokura, signatur and so on, resigned roles
included. The roles are read from Tenor, so no access to
Brønnøysundregistrene is needed. A person who holds a role is its document in
Folkeregisteret, and an organization its document in Enhetsregisteret, both
in Tenor.

Unlike the other find commands, it shows the roles whether or not the holders
exist in Register. Those that do get their party for `--env` under `party`:
`partyUuid`, `partyId` and `user.userId`.

```bash
testudo find roles --organisasjonsnummer 310343013 --env tt02
```
```
Fetching the roles in 310343013 from Tenor
310343013	DAGL	Daglig leder	13812848970	USIKKER KUNDE
310343013	DAGL	Daglig leder	26878799320	ALLSLAGS PRIS
310343013	DTPR	Deltaker med proratarisk ansvar (delt ansvar)	13812848970	USIKKER KUNDE
310343013	DTPR	Deltaker med proratarisk ansvar (delt ansvar)	26878799320	ALLSLAGS PRIS
310343013	REGN	Regnskapsfører	314255275	ELEKTRONISK FANTASIFULL TIGER AS
310343013	LEDE	Styrets leder	13812848970	USIKKER KUNDE
310343013	MEDL	Styremedlem	26878799320	ALLSLAGS PRIS
-> 7 roles in 1 organization
```

| Flag | Default | Description |
| --- | --- | --- |
| `--organisasjonsnummer` | | Required. Comma-separated organization numbers, at most 1000. Those Tenor does not have are named and left out. |
| `--env` | `at23` | Environment: `at22`, `at23`, `tt02` or `yt01`. |
| `--format`, `--columns`, `--out`, `--json` | | See [Output](#output). |

The roles come in Tenor's order, a group at a time. A signing or prokura
rule, such as "Styret i fellesskap", is a role without a type or a holder, in
a group with the rule in `fritekst`. To see who leads an organization
that holds a role, such as the regnskapsfører, run the command again with its
organization number. The [web page](#web-page) shows the roles as cards, with
a button for that.

**JSON** is each organization's document in Enhetsregisteret, as for
`find organizations`, with `rollegrupper` as Tenor has them. A role's holder
is in `person` or `virksomhet`, as in Enhetsregisteret, which testudo fills
with the person's document in Folkeregisteret or the organization's in
Enhetsregisteret, and its party in Register. Each role also gets `role`: the
role in Register for its code, for example `styreleder` for `LEDE`.

```json
[
  {
    "organisasjonsnummer": "311189867",
    "navn": "RIK USENSUELL TIGER AS",
    "organisasjonsform": { "beskrivelse": "Aksjeselskap", "kode": "AS" },
    "…": "…",
    "rollegrupper": [
      {
        "type": { "beskrivelse": "Daglig leder", "kode": "DAGL" },
        "fritekst": [],
        "roller": [
          {
            "type": { "beskrivelse": "Daglig leder", "kode": "DAGL" },
            "fratraadt": "N",
            "…": "…",
            "role": { "source": "ccr", "identifier": "daglig-leder", "urn": "urn:altinn:external-role:ccr:daglig-leder" },
            "person": {
              "foedselsnummer": "04837197991",
              "navn": [{ "fornavn": "FASCINERENDE", "etternavn": "PÆRE", "erGjeldende": true, "…": "…" }],
              "status": [{ "status": "bosatt", "erGjeldende": true, "…": "…" }],
              "…": "…",
              "party": { "partyUuid": "2e257c3a-…", "user": { "userId": 1660656 }, "…": "…" }
            },
            "virksomhet": {}
          }
        ]
      },
      {
        "type": { "beskrivelse": "Signatur", "kode": "SIGN" },
        "fritekst": [{ "plassering": "Styrets leder alene" }],
        "roller": [{ "type": {}, "person": {}, "virksomhet": {}, "…": "…" }]
      }
    ],
    "party": { "partyUuid": "e827be28-…", "partyId": 51291580, "…": "…" }
  }
]
```

A role that an organization holds has `virksomhet.organisasjonsnummer`
instead of `person.foedselsnummer`, and `virksomhet` has the organization's
document in Enhetsregisteret. `party` is left out when the organization or
holder does not exist in Register, `person` and `virksomhet` have only the
number when Tenor does not have the holder either, and both are empty for a
rule. `role` is left out for a rule, and for a code testudo does not know.

**CSV columns:**

One row per role, in `rollegrupper[].roller[]`. A column is the path to its
value in the JSON.

| Column | Description |
| --- | --- |
| `organisasjonsnummer` | The organization the role is in. |
| `navn`, `organisasjonsform.kode` | Its name and organisasjonsform in Enhetsregisteret. |
| `party.partyId`, `party.partyUuid` | Its party id and party uuid in Register. |
| `rollegrupper.type.kode`, `rollegrupper.type.beskrivelse` | The role group, for example `STYR` and `Styre`. |
| `rollegrupper.fritekst.plassering`, `rollegrupper.fritekst.tekst` | The group's free text, for example `Styrets leder alene` for a signing rule. Several entries are comma-separated. |
| `rollegrupper.roller.type.kode`, `rollegrupper.roller.type.beskrivelse` | The role, for example `LEDE` and `Styrets leder`. Empty for a rule. |
| `rollegrupper.roller.role.identifier` | The role in Register, for example `styreleder` for `LEDE`, as `--role` and `--rolleinnehaver` of `find organizations` take it. |
| `rollegrupper.roller.fratraadt` | `J` when the holder has resigned (fratrådt), otherwise `N`. |
| `rollegrupper.roller.ansvarsandel` | A deltaker's share of the liability, for example `50 %`, as Enhetsregisteret writes it. |
| `rollegrupper.roller.person.foedselsnummer` | The fødselsnummer of a person who holds the role. |
| `rollegrupper.roller.person.party.displayName`, `rollegrupper.roller.person.party.dateOfBirth` | The person's name and date of birth in Register. |
| `rollegrupper.roller.person.party.user.userId`, `rollegrupper.roller.person.party.partyId`, `rollegrupper.roller.person.party.partyUuid` | The person's user id, party id and party uuid in Register. |
| `rollegrupper.roller.virksomhet.organisasjonsnummer` | The organization number of an organization that holds the role. |
| `rollegrupper.roller.virksomhet.navn`, `rollegrupper.roller.virksomhet.organisasjonsform.kode` | The organization's name and organisasjonsform in Enhetsregisteret. |
| `rollegrupper.roller.virksomhet.party.displayName`, `rollegrupper.roller.virksomhet.party.partyId`, `rollegrupper.roller.virksomhet.party.partyUuid` | The organization's name, party id and party uuid in Register. |

The default is
`organisasjonsnummer,rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId`:
the roles persons with a user hold. A rule, a role an organization holds and a
person who is not in Register have no `person.party.user.userId`, so CSV with
these columns leaves them out; text and JSON show them.

## Output

| Flag | Description |
| --- | --- |
| `--format text` | Default. One line per party, tab-separated: the fødselsnummer (and name with `--name`) for persons, and organization number, name and the person's fødselsnummer for organizations. For roles, one line per role: organization number, role, role text, holder and name, then the group's free text for a rule and `resigned`. |
| `--format csv` | A header row and one row per party. Choose and order the columns with `--columns`. A column is the path to its value in the JSON, for example `externalRoles.to.party.personIdentifier`, so the names are Tenor's and Register's. They are not the names in the K6 test data (`ssn`, `userPartyId` and so on, from [issue 323](https://github.com/Altinn/altinn-platform-validation-tests/issues/323)). |
| `--format json`, `--json` | Everything: the document from Tenor, a person's in Folkeregisteret or an organization's in Enhetsregisteret, with Tenor's names, and the party in Register under `party`. Useful for finding out what a party looks like, not for test data. For roles, see [find roles](#find-roles). |
| `--columns a,b,c` | The CSV columns, in that order. Only with `--format csv`. |
| `--out <file>` | Writes to the file instead of stdout. The file is only written when everything went well. Missing folders are created. |

A CSV row is left out when one of its columns has no value, for example a
person without a user, or an `externalRoles.to.externalRoles…` column for an
organization that is not an underenhet. testudo says how many rows it skipped. Ask for a few more
rows than you need if the count matters.

### Roles between parties

A person or an organization has the roles testudo found it by in
`externalRoles`, as Register has them (`ExternalRoleAssignment`): each has
`role`, with the `source` (`ccr` for Enhetsregisteret, `cra` for
Sivilrettsforvaltningen), the `identifier` and the `urn`, and the party at
the other end, in `to` when the role is assigned from the party it is on and
in `from` when it is assigned to it. That party is a person or an
organization like the others, with its own document, `party` and
`externalRoles`.

| Found with | Role | Direction |
| --- | --- | --- |
| `find organizations` | The leader's role, or those in `--role`, for example `daglig-leder` | From the organization `to` the person. |
| `find organizations --subunits`, `--unit-type ADOS` | `hovedenhet`, `ikke-naeringsdrivende-hovedenhet` or `administrativ-enhet-offentlig-sektor` | From the underenhet `to` the hovedenhet, which has the person's roles. |
| `find organizations --rolleinnehaver` | The role, for example `revisor` | `from` the enhet the role is registered in, which has its leader's role. |
| `find persons --verge` | The roles in `--verge`, for example `nav-pensjon` | `from` the person the verge has them for. |

```json
{
  "organisasjonsnummer": "310495670",
  "…": "…",
  "party": { "partyUuid": "…", "…": "…" },
  "externalRoles": [
    {
      "role": { "source": "ccr", "identifier": "daglig-leder", "urn": "urn:altinn:external-role:ccr:daglig-leder" },
      "to": { "party": { "personIdentifier": "13886499404", "…": "…" } }
    },
    {
      "role": { "source": "ccr", "identifier": "revisor", "urn": "urn:altinn:external-role:ccr:revisor" },
      "from": {
        "organisasjonsnummer": "313698599",
        "…": "…",
        "externalRoles": [{ "role": { "identifier": "daglig-leder", "…": "…" }, "to": { "party": { "…": "…" } } }]
      }
    }
  ]
}
```

A person in an organization's roles has only its party, not its document in
Folkeregisteret.

In a CSV column, `externalRoles` without brackets gives the values of all the
roles, each once and comma-separated, so `externalRoles.role.identifier` is
`daglig-leder,revisor` above and `externalRoles.to.party.personIdentifier` is
the person's fødselsnummer. With brackets it picks one role, by its
identifier or by its index: `externalRoles[revisor].from.organisasjonsnummer`
or `externalRoles[0].role.identifier`. Other lists, such as
`rollegrupper.fritekst`, work the same way without brackets.

## API

Only in the full build, see [Download](#download).

`testudo serve` makes the find commands available over HTTP. Each command is
an endpoint, and its flags are query parameters with the same names:

| Endpoint | Same as | Query parameters |
| --- | --- | --- |
| `GET /find/persons` | `testudo find persons` | `count`, `kql`, `personstatus`, `verge`, `name`, `json`, `env`, `format`, `columns` |
| `GET /find/organizations` | `testudo find organizations` | `count`, `unit-type`, `min-subunits`, `subunits`, `organisasjonsnummer`, `rolleinnehaver`, `role`, `exact-roles`, `json`, `env`, `format`, `columns` |
| `GET /find/roles` | `testudo find roles` | `organisasjonsnummer`, `json`, `env`, `format`, `columns` |

```bash
testudo serve                                   # listens on localhost:8080
testudo serve --addr :8080                      # listens on all network interfaces
testudo serve --addr :8080 --path-prefix /api   # /api/find/persons and so on
```

`--path-prefix` is for a proxy that passes on a path prefix of its own, as
Azure Static Web Apps passes on `/api`. Every endpoint, `/metrics` included,
is then under the prefix, and paths without it are not found. The metric
names the endpoint without the prefix.

```bash
curl "localhost:8080/find/persons?env=at23&count=3"
curl "localhost:8080/find/persons?env=at23&count=20&columns=party.personIdentifier,party.user.userId,party.partyUuid"
curl "localhost:8080/find/organizations?env=at23&count=10&unit-type=ENK&columns=organisasjonsnummer,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId"
curl "localhost:8080/find/organizations?env=at23&count=5&subunits&columns=organisasjonsnummer,externalRoles.to.organisasjonsnummer"
curl "localhost:8080/find/organizations?env=at23&count=5&role=daglig-leder,styreleder&columns=organisasjonsnummer,externalRoles.role.identifier,externalRoles.to.party.personIdentifier"
curl "localhost:8080/find/roles?env=tt02&organisasjonsnummer=310343013&columns=rollegrupper.roller.role.identifier,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.displayName,rollegrupper.roller.person.party.user.userId"
```

The parameters work as the flags do, with these differences:

- The response is **CSV by default**, with the command's default columns,
  while the command prints text by default. Use `format=json` (or `json`) or
  `format=text` for the others.
- Lists can be comma-separated or repeated: `unit-type=AS,ENK` and
  `unit-type=AS&unit-type=ENK` are the same.
- A boolean without a value is true, as a flag is: `?subunits` is
  `?subunits=true`.
- `out` is not available. An unknown parameter is an error, so a misspelled
  one is not silently ignored.

| Status | When |
| --- | --- |
| `200` | The result, as `text/csv`, `application/json` or `text/plain`. |
| `400` | Invalid parameters, or an environment that is not configured. |
| `404` | Nothing that exists in Register was found, or for `/find/roles`, Tenor has none of the organizations. |
| `502` | Tenor or Register failed. |

Errors are JSON, for example
`{"error": "Invalid data: unknown query parameter \"n\", use one of ..."}`.
Messages about the flags name them as flags, for example `--unit-type`; the
parameter has the same name without the dashes.

The server uses the configuration in [Configuration](#configuration), and logs
each request and what it fetched to stderr. Stop it with Ctrl+C or SIGTERM,
which is how Kubernetes stops a pod; it waits up to 10 seconds for the requests
it is answering.

The [testudo image](../../infra/images/testudo/Dockerfile) runs
`testudo serve --addr :8080`, with the configuration from environment variables
or from a file given with `--config`. The testudo-server image is built from
the same Dockerfile with the server build, which has only `serve` and
`version`, for the container app behind the testudo web page.

### Metrics

`GET /metrics` gives the metrics in the Prometheus text format:

| Metric | What it counts |
| --- | --- |
| `testudo_http_requests_total` | The requests testudo serve has answered, by `handler`, the endpoint such as `/find/persons`, and `code`, the status code. A request that matched no endpoint, such as an unknown path or a POST, has the handler `none`. The requests for `/metrics` are not counted. |
| `go_*`, `process_*` | The Go runtime and the process, such as memory, goroutines and CPU time. |

The counts start at 0 when testudo serve starts.

```bash
curl -s localhost:8080/metrics | grep testudo_
```

### Web page

[helpers/testudo-web](../testudo-web/README.md) is a web page for the find
endpoints. It is deployed to an Azure Static Web App, which passes `/api` on
to testudo serve on the same origin, see
[infra/testudo-web](../../infra/testudo-web/README.md). Served from another
origin, as on your own machine, it calls testudo serve from the browser, so
testudo serve must allow its origin with `--cors-origin`, or the browser does
not let the page read the responses:

```bash
testudo serve --cors-origin http://localhost:8081
testudo serve --addr :8080 --cors-origin https://testudo.example.net
```

The origin is scheme and host, exactly as the browser shows it, without a
trailing slash. Comma-separate or repeat the flag for several pages. Other
origins get no `Access-Control-Allow-Origin`, but `--cors-origin` does not
stop anyone from calling the API; see the note below.

The page builds its form from `GET /options`, which gives the environments,
the columns of each command, with where each column's value comes from under
`columnSources` (`Tenor`, or `Register` for a path through `party` or `role`),
and the values each flag takes, under the flag's
name: `unit-type` (with the name of each unit type), `role`, `rolleinnehaver`,
`personstatus` and `verge`, as JSON. It also gives the roles persons have in
organizations of each unit type, and in the organizations that hold each
`rolleinnehaver` role, in Tenor, so the page only offers those for the chosen
unit types or `rolleinnehaver` role. The tables are in
`internal/parties/personroles_by_unit_type.go` and
`personroles_by_organization_role.go`, made from samples in Tenor, see
[Development](#development).

> [!NOTE]
> The server answers anyone who can reach it, with your keys. Keep the default
> `localhost` unless the network around it is closed.

## notify playwright

Only in the full build, see [Download](#download).

Sends the result of a Playwright run to Slack.

```bash
testudo notify playwright --env at23 --report test-results.json \
  --report-url https://... --playwright-exit 1 --dry-run
```
```
:red_circle: *at23*: 2 of 14 Playwright tests failed
• logs in
• switches language
Report: https://...
```

A test is counted once however many browsers it ran in, and is failed if it
failed in at least one. The message names the first five failed tests, and only
their titles, since error messages can contain test data from prod. If the
report is missing or no tests ran, the message says that the run did not start.

| Flag | Default | Description |
| --- | --- | --- |
| `--env` | | Environment the tests ran against. `prod` is shown as Production. |
| `--report` | `test-results.json` | Path to the Playwright JSON report. |
| `--report-url` | | URL to the published HTML report. |
| `--playwright-exit` | `0` | Exit code from Playwright, shown when no tests ran. |
| `--dry-run` | | Prints the message instead of sending it. |

The message is sent to the webhook in `SLACK_WEBHOOK_URL`.

## Recipes for K6 setup

Run these from `helpers/testudo`, with testudo installed by `make install`, or
with `go run .` in place of `testudo`. Swap `--env` and the file name for each
environment.

**Persons who can log in.** A personal token from the token generator needs
the fødselsnummer, user id and party uuid:

```bash
testudo find persons --count 20 --env at23 --format csv \
  --columns party.personIdentifier,party.user.userId,party.partyId,party.partyUuid \
  --out ../../K6/testdata/my-area/persons/at23.csv
```

**An organization and its daglig leder.** For tests where a person acts on
behalf of an organization:

```bash
testudo find organizations --count 20 --env at23 --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid
```
```
organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid
312495333,aed79ea7-6c4c-4d78-96b4-99a9f467d684,02925098526,21057293,e7128b95-ef21-43bb-ac67-5db998d8ba3a
310428558,fa9dace2-cf15-4cc3-86fe-e7acc9727607,15828299376,20139712,1a9958e8-0410-448b-a3dd-3b4f47d18e87
```

**Other organisasjonsformer.** An `ENK` with its innehaver, or a mix:

```bash
testudo find organizations --count 10 --env at23 --unit-type ENK --format csv \
  --columns organisasjonsnummer,organisasjonsform.kode,externalRoles.role.identifier,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId
testudo find organizations --count 10 --env at23 --unit-type AS,ENK,NUF --format csv \
  --columns organisasjonsnummer,organisasjonsform.kode,externalRoles.to.party.personIdentifier
```

**A konkursbo and its bostyrer.** For tests of what the bostyrer can do on
behalf of the konkursbo:

```bash
testudo find organizations --count 10 --env at23 --unit-type KBO --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles[bostyrer].to.party.personIdentifier,externalRoles[bostyrer].to.party.user.userId,externalRoles[bostyrer].to.party.partyId,externalRoles[bostyrer].to.party.partyUuid
```

**A partsrederi and its bestyrende reder.** For tests of what the bestyrende
reder can do on behalf of the partsrederi:

```bash
testudo find organizations --count 10 --env at23 --unit-type PRE --role bestyrende-reder --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyId,externalRoles.to.party.partyUuid
```

**A person with a given ER role.** For example the styreleder, for tests of
roles other than daglig leder. Without `--unit-type` the organizations are of
any unit type that has a styreleder; add `--unit-type AS` for only `AS`:

```bash
testudo find organizations --count 10 --env at23 --role styreleder --format csv \
  --columns organisasjonsnummer,party.partyUuid,organisasjonsform.kode,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid
```

**One person with several ER roles.** For example a daglig leder who is also
styreleder, in any unit type that has both, for tests of what a person with
both roles can do:

```bash
testudo find organizations --count 10 --env at23 --role daglig-leder,styreleder --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.role.identifier,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid
```

**A person with only the ER roles you choose.** For tests where other roles
would give the person more access, add `--exact-roles`, for example a
kontaktperson in an `NUF` who has no other role there:

```bash
testudo find organizations --count 10 --env at23 --unit-type NUF --role kontaktperson --exact-roles \
  --format csv --columns organisasjonsnummer,navn,party.partyId,party.partyUuid,externalRoles.to.party.personIdentifier
```

**Rolleinnehaver.** Organizations that are regnskapsfører (or revisor, or
forretningsfører, or another [rolleinnehaver](#rolleinnehaver)) in at least one
enhet, with their daglig leder:

```bash
testudo find organizations --count 10 --env at23 --rolleinnehaver regnskapsforer --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid
```

Add the enhet the role is from and its leader, for tests where the daglig
leder of the regnskapsfører acts for that enhet, or where the enhet gives the
regnskapsfører access first:

```bash
testudo find organizations --count 10 --env at23 --rolleinnehaver regnskapsforer --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyId,externalRoles.to.party.partyUuid,externalRoles.from.organisasjonsnummer,externalRoles.from.party.partyUuid,externalRoles.from.externalRoles.to.party.personIdentifier,externalRoles.from.externalRoles.to.party.user.userId,externalRoles.from.externalRoles.to.party.partyId,externalRoles.from.externalRoles.to.party.partyUuid
```

**Underenheter with their hovedenhet.** For tests of access that is inherited
from the hovedenhet:

```bash
testudo find organizations --count 10 --env at23 --subunits --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.organisasjonsnummer,externalRoles.to.party.partyUuid,externalRoles.to.externalRoles.to.party.personIdentifier,externalRoles.to.externalRoles.to.party.user.userId
```
```
organisasjonsnummer,party.partyUuid,externalRoles.to.organisasjonsnummer,externalRoles.to.party.partyUuid,externalRoles.to.externalRoles.to.party.personIdentifier,externalRoles.to.externalRoles.to.party.user.userId
315643686,fd22c551-dd23-4981-92f3-932a2fa90512,313964647,23834704-1cda-466b-8225-8724512690dc,03834198176,20588323
```

**ADOS units with their hovedenhet.** For tests of access that an `ADOS` unit
inherits from the organization it belongs to:

```bash
testudo find organizations --count 10 --env at22 --unit-type ADOS --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.organisasjonsnummer,externalRoles.to.party.partyUuid,externalRoles.to.organisasjonsform.kode,externalRoles.to.externalRoles.to.party.personIdentifier,externalRoles.to.externalRoles.to.party.user.userId,externalRoles.to.externalRoles.to.party.partyId,externalRoles.to.externalRoles.to.party.partyUuid
```

**Organizations with many underenheter.** For example to test lists or paging:

```bash
testudo find organizations --count 10 --env at23 --min-subunits 3 --format csv \
  --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier
```

**Known organizations.** When a test needs a given organization, or to check
that the ones in a file still exist and have the same ids:

```bash
testudo find organizations --organisasjonsnummer 313490114,312495333 --env at23 --format csv \
  --columns organisasjonsnummer,party.partyId,party.partyUuid,externalRoles.to.party.personIdentifier
```

**Dead persons.** For tests of what happens with a user who has died:

```bash
testudo find persons --personstatus doed --count 5 --env at23 --format csv \
  --columns party.personIdentifier,party.user.userId,party.partyUuid,party.dateOfDeath
```

**A verge and the person the verge acts for.** For tests where a verge acts
for another person, with a role from Sivilrettsforvaltningen:

```bash
testudo find persons --verge nav-pensjon --count 10 --env tt02 --format csv \
  --columns party.personIdentifier,party.user.userId,party.partyUuid,externalRoles.from.party.personIdentifier,externalRoles.from.party.partyUuid
```

**Persons with something special.** Write your own KQL for Folkeregisteret.
The field names are the ones Tenor uses:

```bash
testudo find persons --count 10 --env at23 --kql 'personstatus:"bosatt" AND sivilstand:"gift"' \
  --format csv --columns party.personIdentifier,party.user.userId,party.partyUuid
```

**One file per environment:**

```bash
for env in at22 at23 tt02 yt01; do
  testudo find organizations --count 20 --env $env --format csv \
    --columns organisasjonsnummer,party.partyUuid,externalRoles.to.party.personIdentifier,externalRoles.to.party.user.userId,externalRoles.to.party.partyUuid \
    --out ../../K6/testdata/my-area/organizations/$env.csv
done
```

### Reading the file in K6

Give new files testudo's column names, so they can be made again without
renaming anything. The names are paths with dots, and sometimes brackets, so
read them with brackets in K6.
Then read the file in `setup()`:

```js
import { fetchTestData, getItemFromList } from "../../../helpers.js";

export function setup() {
    return fetchTestData(`my-area/organizations/${__ENV.ENVIRONMENT}.csv`);
}

export default function (rows) {
    const row = getItemFromList(rows);
    // row.organisasjonsnummer, row["party.partyUuid"], row["externalRoles.to.party.personIdentifier"],
    // row["externalRoles.to.party.user.userId"], row["externalRoles.to.party.partyUuid"]
}
```

`fetchTestData()` reads from `main` on GitHub. To try a new file before it is
merged, serve `K6/testdata` locally:

```bash
(cd K6 && npm install && npm run serve)         # in another terminal
USE_LOCAL_TEST_DATA=true k6 run K6/api/tests/my-area/my-test.js
```

Existing files often use other column names, such as `orgNo` or `pid`. The
[`generate` helper](../../K6/testdata/README.md#setup) in the test data README
runs testudo and replaces the header row with the names the file uses.

> [!WARNING]
> A file made again gets other identities than before. Check what else reads
> the file, and read
> [Before you replace a file](../../K6/testdata/README.md#before-you-replace-a-file).

## k6 generate

Only in the full build, see [Download](#download).

Makes the Kubernetes manifests that run the tests in a K6 config file
(`functional.yaml`, `smoke.yaml`, `healthcheck.yaml`, `breakpoint.yaml` or
`browser.yaml` under `K6/`) in the k6 cluster, for every environment in the file
where the test is enabled, and the CronJob that runs them on a schedule. The
code was moved here from
[actions/generate-k6-manifests](https://github.com/Altinn/altinn-platform/tree/main/actions/generate-k6-manifests)
in altinn-platform, and the manifests hold the same values, except that the `generated-by`
label on the ConfigMaps, TestRuns, runner pods and CronJobs is `testudo`. The
generator in altinn-platform wrote `k6-action-image`, and `github-action` on the
CronJobs. The CronJobs are made and applied with testudo, and run testudo, see
[Schedules](#schedules). The ad-hoc breakpoint workflows still use the action
from altinn-platform.

Run it from the root of the repository, since the paths in the config files are
relative to it. `k6` must be on PATH, since it makes the k6 archives. testudo
makes the ConfigMaps and TestRuns itself, without kubectl or jsonnet, and sends
nothing to a cluster.

```bash
testudo k6 generate K6/api/tests/portaler/smoke.yaml
testudo k6 apply
```

| Folder | Contents |
| --- | --- |
| `.dist/<test id>/` | `configmap.json` with the k6 archive, and `testrun.json` for the k6 operator. This is what you apply, with [k6 apply](#k6-apply). |
| `.conf/` | `expanded-configfile.yaml`, the config file with all defaults filled in, and `<test id>/tweaked-testconfig.json`, the k6 options for each test. |
| `.build/<test id>/` | `archive.tar`, the k6 archive. |
| `.cronjobs/` | The CronJob for the config file, e.g. `K6_api_tests_portaler_smoke.json`. It is kept apart from `.dist/`, so applying the tests never changes a schedule. |

The four folders are emptied first, so manifests from an earlier run are not
applied by mistake.

The tests are made at the same time, as many at once as `--parallel` says. The
default is the number of CPUs testudo may use, which in a container is its CPU
limit. Each test runs `k6 archive`, so this is also how many k6 processes run at
once.

A test that fails does not stop the others. testudo lists every test that
failed, in the order of the config file and with its test id, and exits with a
non-zero code. A test that fails leaves nothing in `.dist/`, so applying `.dist/`
after a failed run only applies the tests that were made in full. testudo
checks that k6 is on PATH before it reads the config file or empties the
folders, so a missing k6 is one error and changes nothing.

Every test in a run gets the time the command started, in
`MANIFEST_GENERATION_TIMESTAMP` and the `generation_timestamp` label. The
TestRun name and its `uniq_name` label are
`<environment>-<timestamp>-<five characters>`, where the five characters are
made from the test id and the timestamp, so each test in a run gets its own
name.

A test runs in an environment unless its context says `enabled: false` under
`test_type:`. Leaving out `enabled:` means enabled, also when `test_type:` is
there. The generator in altinn-platform, which the ad-hoc breakpoint workflows
still use, skips a `test_type:` without `enabled:`, so write `enabled: true` in
the files they run until they use testudo.

### Schedules

The CronJob runs the tests in the config file on the schedule in `schedule:`, a
cron expression at the top of the file:

```yaml
namespace: portaler
schedule: "30 6 * * 1-5" # 06:30 on weekdays
base_dir: K6/api/tests/portaler/
test_definitions:
  ...
```

Without `schedule:`, functional, healthcheck and browser tests run every 15
minutes (`*/15 * * * *`), and smoke tests every hour (`0 * * * *`). Breakpoint
tests only get a CronJob when their file has a `schedule:`.

`--cronjobs-only` makes only the CronJobs, which do not need k6:

```bash
testudo k6 generate --cronjobs-only K6/api/tests/portaler/smoke.yaml K6/api/tests/portaler/functional.yaml
```

The [Generate and Apply K6 CronJobs](../../.github/workflows/apply-cronjobs.yaml)
workflow makes the CronJobs for all the config files this way, with testudo
built from the same commit, and applies them. It runs on main when a config file
or testudo's CronJob code changes, so a new config file gets its CronJob and a
new `schedule:` takes effect once it is merged. A CronJob for a config file that
was deleted is not deleted from the cluster.

Each run of a CronJob clones main and runs
`testudo k6 generate --slack test <config file>` in the `k6-action` image from
[infra/images/k6-action](../../infra/images/k6-action/Dockerfile), and then
[`testudo k6 apply`](#k6-apply), which starts the tests all at once, or one at a
time for a file with `run: sequential`. The image is pinned to the commit tag of
one build, in `cronJobImage` in
[internal/k6manifest/cronjob.go](internal/k6manifest/cronjob.go), so a change to
testudo reaches the CronJobs only when that tag is moved to a newer build. If
testudo fails for a test, the tests it made are still applied, and the Job
fails, without retries, since a retry would start those tests again. The Job
also fails when `k6 apply` reports a failed test, which it can only do one at a
time.

The CronJob names and files are made from the path of the config file, the
same way the `hack/cronjob.jsonnet` that testudo replaced made them, so
testudo's CronJobs replaced the old ones in the cluster. A name longer than 52
characters loses its vowels.

Arguments after `--` are given to k6 in the TestRun. Each `-e` or
`--env KEY=VALUE` among them is also set as an environment variable for the
test, which is how an ad-hoc breakpoint run sets the load:

```bash
testudo k6 generate K6/api/tests/access-management/consent/breakpoint.yaml -- --env BREAKPOINT_STAGE_TARGET=50 --env BREAKPOINT_STAGE_DURATION=5m
```

`--slack` picks the Slack secret the tests get, and so the channel they post
failed checks to. `test`, the default, gives `slack-test`, so a run from a
branch or a laptop does not post to the team channels. `environment` gives
`slack-dev` for at22, at23 and yt01, and `slack-prod` for tt02 and prod:

```bash
testudo k6 generate --slack environment K6/api/tests/portaler/smoke.yaml
```

A key the config file format does not have, for example a typo such as
`enviroment:`, is an error, so it is not silently ignored.

## k6 apply

Only in the full build, see [Download](#download).

Applies the manifests that [k6 generate](#k6-generate) wrote to `.dist/`, and so
starts the tests in the k6 cluster. Run it in the folder `k6 generate` ran in.
`kubectl` must be on PATH, with access to the cluster. `--context` picks the
kubeconfig context, as it does for kubectl.

```bash
testudo k6 generate K6/api/tests/portaler/smoke.yaml
testudo k6 apply --context k6tests-cluster
```

By default the tests are applied all at once, the same as
`kubectl apply --server-side -f .dist/ -R`, and `apply` returns as soon as they
are applied.

### One test at a time

With `run: sequential` at the top of the config file, the tests are applied one
at a time, in the order of the file:

```yaml
namespace: access-management
run: sequential # parallel (the default) or sequential
base_dir: K6/api/tests/access-management/enduser/activity-log
test_definitions:
  ...
```

Each enabled test in each environment is one TestRun: the contexts of the first
test in the file, then those of the next, and so on. `apply` applies one, asks
for the stage of its TestRun every 10 seconds, and applies the next when the
stage is `finished`. `--sequential` does the same for a file without
`run: sequential`.

A test that fails does not stop the others. A test fails when its TestRun ends
in stage `error`, is deleted before it has finished, or has not finished within
`--timeout` (30 minutes by default). A test that runs out of time is left
running while the next one starts. Asking for the stage may fail now and then,
but a test fails when it fails three times in a row. When `apply` is done, it
lists every failed test with its test id and exits with a non-zero code.

`--follow` prints the logs of the runners of each test while it runs. It only
works when the tests are applied one at a time. It replaces
`hack/apply-one-by-one.sh`:

```bash
testudo k6 apply --sequential --follow --context k6tests-cluster
```

And this replaces `hack/run_all.sh`, which ran every test in the repository
that way:

```bash
shopt -s globstar
for f in K6/**/{smoke,functional,healthcheck,browser}.yaml; do
  testudo k6 generate "$f" && testudo k6 apply --sequential --follow --context k6tests-cluster
done
```

`k6 generate` writes two annotations on the TestRuns of a file with
`run: sequential`: `testudo/run: sequential`, and `testudo/order` with the
place of the test in the file, counted from 1. So `apply` needs nothing but
`.dist/`, and one TestRun that says sequential makes `apply` take all of them
one at a time. The TestRuns of other files do not get them and are the same as
before, and the runner pods never get them.

The CronJobs run `k6 apply` too (see [Schedules](#schedules)), so with
`run: sequential` a CronJob's Job runs until the last test of its file has
finished. Keep the whole run shorter than the schedule of the file: the
CronJobs do not start a run while the one before is still going, so the next
one is skipped. `apply` waits up to `--timeout` for each test.

## k6 run-all

Only in the full build, see [Download](#download).

Runs the `run-all.js` of one or more test folders under `K6/`, and sums up the
results when all have run. Every test folder has a `run-all.js` that runs each
test in the folder once, which is the quick way to see whether a change to
something the tests share broke anything. The folders run one after the
other, and testudo exits with a non-zero code when one of them failed.

Run it from the root of the repository. `k6` must be on PATH. By default the
tests run on your machine, with the environment variables of your shell, so
load the env script of the environment first, see
[K6/example_env](../../K6/example_env/README.md):

```powershell
. .\.conf\at23.ps1
testudo k6 run-all K6/api/tests/portaler K6/api/tests/register
```

Arguments after `--` are given to k6, e.g. `-- --quiet` to leave out the
progress, or `-- -e KEY=VALUE`. A path to a `run-all.js` is taken as its
folder.

testudo does not run the `run-all.js` itself, but a script it writes to
`.run-all/<n>-<folder>/entry.js`, which runs the `run-all.js` as it is, with
its own options, setup and teardown. The script also counts the errors that
stop setup, an iteration or teardown, and prints a summary that testudo reads
in place of the k6 end-of-test summary. `.run-all/` is emptied first.

### Summary

When all the folders have run, testudo prints:

```text
testudo k6 run-all summary
  environment:    at23
  ran:            on this machine
  duration:       1m23s
  run-all.js:     2 ran, 1 passed, 1 failed
  checks:         131 ran, 128 passed, 3 failed
  HTTP requests:  88 sent, 4 failed
  errors:         1

RESULT  CHECKS  FAILED  REQUESTS  FAILED  ERRORS  DURATION  FOLDER
passed  45      0       30        2       0       12.3s     K6/api/tests/portaler
FAILED  86      3       58        2       1       51.7s     K6/api/tests/access-management/enduser/activity-log

FAILED: K6/api/tests/access-management/enduser/activity-log
  - an error stopped 1 iteration, so the tests after it did not run; see the log above
  - check failed 3 of 6 times: G > H > Status is 200
  - threshold crossed: checks rate>0.99
  - k6 exited with code 99
```

| Line | What it counts |
| --- | --- |
| `run-all.js` | The folders that ran, and how many passed and failed. |
| `checks` | Every time a `check()` ran, passed or failed, as k6 counts them. A check that runs in a loop counts once for each time. The failed checks are listed with their groups, outermost first. |
| `HTTP requests` | The requests the tests sent, and those k6 counts in `http_req_failed`: no response, or a status that is not 2xx or 3xx. A test that expects a 4xx gets one, so a failed request alone does not fail the `run-all.js`. |
| `errors` | The times an error stopped setup, an iteration or teardown. A `run-all.js` runs its tests in one iteration, so an error in one test stops the tests after it, and an error in setup stops them all. The error is in the k6 log above the summary. |

A `run-all.js` passes when it ran, every check passed, every threshold held, no
error stopped it, and k6 exited with code 0.

The summary counts checks, not tests: the tests in a `run-all.js` run in one
k6 iteration, and k6 does not know which test a check belongs to. The
duration in the table is how long k6 ran, and in the header how long the whole
run took.

### In the k6 cluster

With `--in-kubernetes`, each `run-all.js` runs as a TestRun in the k6 cluster,
in the environment given with `--environment`. `kubectl` must be on PATH, with
access to the cluster, and `--context` picks the kubeconfig context:

```bash
testudo k6 run-all --in-kubernetes --environment at23 --context k6tests-cluster K6/api/tests/access-management/enduser/activity-log
```

For each folder, testudo makes the k6 archive of the script, a ConfigMap and a
TestRun in `.run-all/<n>-<folder>/`, applies them, and prints the logs of the
runner while it runs, as [`k6 apply --follow`](#one-test-at-a-time) does. It
waits up to `--timeout` (30 minutes by default) for each folder, and reads the
summary from the logs. A TestRun that ends in stage `error` or runs out of time
fails the folder, and one that runs out of time is left running.

The TestRun is made like the one [k6 generate](#k6-generate) makes for a
functional test, with one runner in the default node pool, and with these
differences:

- The namespace is the one in the config files (`functional.yaml`,
  `smoke.yaml` and so on) in the folder and the folders below it. `--namespace`
  picks another, and must be given when they have none or more than one.
- The runner gets the secrets those config files give their tests in the
  environment, also for tests that are not enabled there, the token generator
  credentials, and each secret given with `--secret`. The secrets are optional,
  so a secret that does not exist in the namespace is left out and the test
  still starts.
- The metrics are not sent to Prometheus, so the run does not show in Grafana
  or count in the SLOs, and nothing is posted to Slack.
- The test id is `<environment>-run-all-<folder>`, the test name `run-all`, and
  the ConfigMap is `run-all-<TestRun name>`, so two runs at the same time do
  not overwrite each other. The cleaner deletes them as it deletes the others.

## version

Shows which build of testudo you have: the variant, the release it is from,
the commit it was built from, when that commit was made, and the Go version and
platform it was built for. The variant is `slim` for the slim build, `full`
for the full build (see [Download](#download)), and `server` for the server
build in the testudo-server image. The release line is only there
for a binary from a release; it is the release the
[update warning](#update-warning) compares with.

```bash
testudo version
testudo version --json
```

```text
variant:     slim
release:     testudo-slim-latest
commit:      19963b6680dbcbb1328e5a459a827fcf1590384d
commit time: 2026-11-26T11:37:50Z
go:          go1.27.2
platform:    linux/amd64
```

Go records the commit when testudo is built in a git checkout, as
[make build](#build) and the [releases](#download) are. If the
checkout had changes that were not committed, the commit line says so. `go run`
records no commit, so it is `unknown`. A testudo installed with
`go install …@<version>` has a `version:` line instead of a commit. The config
file is not read, so `version` works even when the config file is broken.

## What testudo does not do

testudo only finds parties that already exist. It does not create
delegations, access packages, consents, system users or resources in the
Resource Registry. Test data that needs those is listed in
[Cannot be made with testudo](../../K6/testdata/README.md#cannot-be-made-with-testudo),
and is still made by K6 scripts.

## Development

```bash
make check    # gofmt, then go vet and the tests for the full, the slim and the server build
make fmt      # formats the code
```

| Folder | Contents |
| --- | --- |
| `cmd/` | The root command and `version`. `commands_full.go`, `commands_slim.go` and `commands_server.go` say which commands each build has, and are the only files with a build constraint. |
| `cmd/find/` | `find persons`, `find organizations` and `find roles`: their flags and help. |
| `cmd/serve/` | `serve`: the API, and in `metrics.go` its metrics. |
| `cmd/notify/`, `cmd/k6/` | `notify playwright`, `k6 generate`, `k6 apply` and `k6 run-all`. Only `commands_full.go` imports `notify` and `k6`. `find` is imported by it and `commands_slim.go`, and `serve` by it and `commands_server.go`, so each build contains only its own commands. |
| `internal/finder/` | What `find` and `serve` share: the options of each find command, their checks, the CSV columns, and the run that fetches and prints the result. |
| `internal/output/` | Text, JSON and CSV output, the columns as JSON paths, and `--out`. |
| `internal/clients/` | Sets up the Tenor and Register clients from the configuration. |
| `internal/updatecheck/` | Finds out whether a newer build of the release is out, and the warning testudo prints then. |
| `internal/parties/` | Finding persons and organizations: the Tenor queries and the Register lookup. |
| `internal/tenor/` | Tenor client and KQL helpers. `tenortest/` has fakes for tests. |
| `internal/register/` | Register client. `registertest/` has fakes for tests. |
| `internal/maskinporten/`, `internal/platformtoken/` | Tokens for Tenor and Register. |
| `internal/config/` | Reads `~/.testudo.yaml` and environment variables. |
| `internal/playwright/`, `internal/slack/` | Reading the Playwright report and sending to Slack, for `notify playwright`. |
| `internal/k6manifest/` | Reads the K6 config files and makes the manifests for `k6 generate`. `testrun.go` makes the TestRun. `apply.go` applies them for `k6 apply`, with kubectl; its tests use a fake kubectl, so they need no cluster. `runall.go` makes the TestRun for `k6 run-all --in-kubernetes`, and reads the namespace and secrets from the config files of a folder. `assets/` has the default load profile for each test type and the k6 cluster config. `testdata/` has example config files and the expected output, made at a fixed time (1700000000000 in Unix milliseconds) so the timestamps and TestRun names in it are as they are. The expected TestRun and CronJob files were made with jsonnet, so the tests compare them as JSON values, not as text. |
| `internal/k6runall/` | Runs the `run-all.js` of folders for `k6 run-all`, on this machine or in the k6 cluster, and makes the summary. `assets/entry.js` is the script testudo runs in place of a `run-all.js`. `testdata/` has small `run-all.js` files that send no requests; the tests run them with k6. |
| `internal/tools/` | Checks that the programs a command runs, such as k6 and kubectl, are on PATH. A command calls `tools.Require` before it starts. |
| `internal/buildinfo/` | The commit, commit time and Go version Go recorded in the binary, for `version`. |

`TestGenerate` and `TestWriteRunAll` in `internal/k6manifest/`, and the tests
in `internal/k6runall/`, run k6, and fail when it is not on PATH. Install k6
before you run the tests.

`internal/parties/personroles_by_unit_type.go`, the roles persons have in each
unit type, is made from Tenor. `--role` without `--unit-type` searches the
unit types it has the roles for, and the web page offers only those roles for
the chosen unit types. Make it again when a unit type or a role in `--role` is
added, which `TestPersonRolesByUnitType` notices. It reads up to
500 organizations of each unit type, with the Maskinporten key in
`~/.testudo.yaml`:

```bash
go test ./internal/parties -run TestGeneratePersonRolesByUnitType -generate -timeout 30m
```

`internal/parties/personroles_by_organization_role.go`, the roles persons have
in the rolleinnehavere of each role in `--rolleinnehaver`, is made the same
way, so the web page offers only those roles for the chosen role. It finds up
to 500 rolleinnehavere of each role through the enheter the role is in, as
`--rolleinnehaver` does, and reads the hovedenhet of one that is an
underenhet. Make it again when a role in `--rolleinnehaver` or `--role` is
added, which
`TestPersonRolesByOrganizationRole` notices:

```bash
go test ./internal/parties -run TestGeneratePersonRolesByOrganizationRole -generate -timeout 30m
```

Editors that use gopls see the full build, and leave `commands_slim.go` and
`commands_server.go` out. To work on the slim or the server build, set
`"buildFlags": ["-tags=slim"]` or `"buildFlags": ["-tags=server"]` in the gopls
settings.

The [Test and release testudo](../../.github/workflows/release-testudo.yaml)
workflow runs `make check` on pull requests that change testudo. On `main` it
also runs `make build-all` for each build and publishes the binaries as the
[testudo-latest and testudo-slim-latest](#download) releases.

The code is in English. Words from the domain that have no good English
equivalent stay in Norwegian, for example hovedenhet, underenhet, daglig leder,
rolleinnehaver and verge, as do field names from Tenor and Enhetsregisteret.
What testudo outputs has only Tenor's and Register's names; the Go code has a
few of its own, such as person role for a role in `--role`.

## Sources

What testudo is built on, and where to look when something changes.

**Tenor (Skatteetaten)**

- [Tenor documentation](https://skatteetaten.github.io/testnorge-tenor-dokumentasjon/)
  and the [technical API description](https://skatteetaten.github.io/testnorge-tenor-dokumentasjon/api/teknisk/):
  the search API (`/api/testnorge/v2/soek/{freg|brreg-er-fr}`), paging with
  `seed`, and the `kildedata` in each hit.
- [Advanced search in Folkeregisteret (PDF)](https://skatteetaten.github.io/testnorge-tenor-dokumentasjon/assets/files/avansert_s%C3%B8k_freg-8ab07e93b9bd366722bd03b46a0d489b.pdf):
  the field names you can use in `--kql`.
- [Kibana Query Language](https://www.elastic.co/guide/en/kibana/current/kuery-query.html):
  the syntax Tenor's KQL is based on.
- [Tenor in the browser](https://testdata.skatteetaten.no): handy for trying a
  query before you put it in `--kql`.

**Maskinporten (Digdir)**

- [JWT grant](https://docs.digdir.no/docs/Maskinporten/maskinporten_protocol_jwtgrant):
  how testudo gets the token for Tenor, with the scope
  `skatteetaten:testnorge/testdata.read`.

**Enhetsregisteret (Brønnøysundregistrene)**

- [API documentation](https://data.brreg.no/enhetsregisteret/api/dokumentasjon/no/index.html):
  role groups and roles in `kildedata`.
- [Role types](https://data.brreg.no/enhetsregisteret/api/roller/rolletyper):
  the codes behind `--role` and the leader (`DAGL`, `INNH`, `LEDE`,
  `BOBE` and so on).
- [Organisasjonsformer](https://data.brreg.no/enhetsregisteret/api/organisasjonsformer):
  the codes behind `--unit-type`, and `BEDR`, `AAFY` and `ADOS` for underenheter.

**Altinn**

- [altinn-register](https://github.com/Altinn/altinn-register): the parties
  query testudo uses (`/register/api/v1/access-management/parties/query`), and
  how Register imports Enhetsregisteret, for example
  [CcrImportJob.cs](https://github.com/Altinn/altinn-register/blob/main/src/apps/Altinn.Register/src/Altinn.Register/PartyImport/Ccr/CcrImportJob.cs).
  The link from an underenhet to its hovedenhet is the external role
  `hovedenhet` (or `ikke-naeringsdrivende-hovedenhet`). `ExternalRoleAssignment`
  in Altinn.Register.Contracts is the shape of `externalRoles`: `role`, with
  `source`, `identifier` and `urn`, and `from` and `to`.
- [RoleSyncService.cs](https://github.com/Altinn/altinn-auth/blob/main/src/apps/Altinn.AccessManagement/src/Altinn.AccessMgmt.Core/HostedServices/Services/RoleSyncService.cs)
  in altinn-auth: how Access Management syncs the roles from Register, and
  turns the hovedenhet role into the parent of an underenhet.
- [Test token generator](https://github.com/Altinn/AltinnTestTools/tree/master/TokenGenerator):
  the platform access token for Register. K6 uses the same service, see
  [K6/token-generator.js](../../K6/token-generator.js).
- [altinn-platform-validation-tests#323](https://github.com/Altinn/altinn-platform-validation-tests/issues/323):
  the column names the K6 test data uses. testudo's CSV does not follow them,
  see [Output](#output).
- [beOmTilgang.ts](https://github.com/Altinn/altinn-access-management-frontend/blob/main/playwright/tenor/commands/beOmTilgang.ts)
  in altinn-access-management-frontend: how the Playwright tests used Tenor
  before testudo.

**K6**

- [k6 archive](https://grafana.com/docs/k6/latest/reference/archive/): what
  `k6 generate` puts in the ConfigMap, and why `--env` values are baked into
  it.
- [k6-operator](https://github.com/grafana/k6-operator): the `TestRun`
  resource that runs the archive in the cluster.

**Go libraries**

- [cobra](https://github.com/spf13/cobra) for the commands and flags,
  [viper](https://github.com/spf13/viper) for the config file, and
  [jwx](https://github.com/lestrrat-go/jwx) for the Maskinporten JWT.
- [yaml.v3](https://github.com/go-yaml/yaml) for the K6 config files, and
  [k8s.io/api](https://github.com/kubernetes/api) for the ConfigMap.
- [client_golang](https://github.com/prometheus/client_golang) for the
  metrics of testudo serve.
