# testudo web

A web page for [testudo serve](../testudo/README.md#api): a form for finding
test persons and organizations, the result as a table (or JSON) with Copy and
Download, who has the roles in each organization, and the `testudo find`
command that does the same. The navbar chooses what to find, and the address
says which, for example `#organizations`, so Back works and a mode can be
bookmarked.

The page is in Norwegian, with the words Altinn 3 uses for users, from
[Ordliste Altinn autorisasjon](https://docs.altinn.studio/nb/authorization/getting-started/terms/):
an organization is a virksomhet, a role is a role in Enhetsregisteret
(ER-rolle), not one of the Altinn roles that access packages replace, what a
verge may do is a vergefullmakt, shown by its access package, and the page
says handle på vegne av rather than the Altinn 2 word avgiver. Only the text on the page is translated. The
addresses, query parameters, column names, the `testudo find` command, and
Copy and Download are as testudo has them, so they work with the CLI and the
API.

Teknisk, under the Finn button and closed at first, has what is only
needed now and then: the columns, JSON instead of columns, and the
`testudo find` command that does the same as the form.

Over the result, tags say what was searched for: the environment and only
what was chosen, e.g. tt02, Organisasjonsform: AS, ENK and ER-rolle:
styreleder. When the form, the environment or the tab no longer says the same,
the tags are struck through and faded with the result, and a note says to press
Finn.

Under Virksomheter the table shows each organization with the person it was
found with: Organisasjonsnummer, Navn, Rolle and Fødselsnummer. Rolle i annen
enhet adds the role and the enhet it is registered in (Registrert hos), and
Finn underenheter i stedet adds the hovedenhet. Columns that are empty
outside such a search can only be checked under Teknisk during it, since
testudo leaves out rows with an empty column.

Under Personer, Hvilke personer? is a list with Alle personer, the default,
Personer som er verge, Personer som har verge and Døde personer, so it stays
one line as kinds of persons are added. Døde personer is `--dead`, with the
date of death; Access Management does not let anyone give a fullmakt to a dead
person, and removes the fullmakter of a person who dies. Personer som er verge
and Personer som har verge
find pairs of a verge and a ward (vergehaver) with
[--verge](../testudo/README.md#verges), which needs a verge role, so
`skatteetaten-skatt` is chosen if no role is. The table shows the pair as two
columns, Verge and Har verge, each with an icon and "fødselsnummer, name". A
click on a row opens links to the vergemål in Access Management, in the
environment it was found in: for the verge, Gå til vergemål i Altinn, the
fullmakter received from the ward (`received-from/<ward party UUID>`), and
for the ward, Gå til vergemål-fullmaktsoversikt (`poa-overview`), each with
the fødselsnummer to log in with. The am.ui addresses are those in
`K6/example_env`. The ward columns, with the ward's party UUID for the link,
are checked for this, and can only be checked with Er verge or Har verge,
since they are empty without them. Under Virksomheter, no unit type
is chosen at first: that gives AS, or with a person role, organizations of
every unit type that has it, as
[--person-role without --unit-type](../testudo/README.md#person-roles-without-a-unit-type)
does. Rolle i en annen enhet finds revisorer, regnskapsførere and the other
organizations that hold an
[organization role](../testudo/README.md#organization-roles), and then
Personens rolle i Enhetsregisteret lists only the roles the holders of that
role have in Tenor. Akkurat disse rollene under it gives a person with the chosen roles
and no others, as
`--exact-person-roles` does.

A click on an organization in the table opens it to the roles in it, from
`GET /find/roles`: a card with its unit type, place, næring and when it was
founded, followed by a card per role group with who holds each role:
fødselsnummer or organization number and date of birth, each with
Copy, and tags for resigned, dead, deleted and not in Register. The party IDs
and UUIDs, of organizations and persons, are left out of the table and the
cards, since they are for export: Copy and Download have them. For an organization that holds a role, such as the
regnskapsfører, a button shows its daglig leder. This needs the
`organizationIdentifier` column. Found by organization number, the
organizations are open from the start, and the address has the numbers and
environment, for example `?orgno=310343013&env=tt02#organizations`, so a link
opens the same roles. A link to `#roles`, from when the roles had a tab of
their own, opens Virksomheter.

Spesial-caser, the third tab, lists test subjects that cannot be found by
searching Tenor but that the tests in this repository use: persons with many
parties (who can act on behalf of many), persons with many samtykker (from the consent tests in
altinn-access-management-frontend), system users, an app that takes a system
user, and a virksomhet with many fullmaktshavere. They are given by
fødselsnummer and organization number, the identifiers people log in and
search with, not by party IDs or UUIDs, and the persons with their names and
whom to act on behalf of. Each shows its test
data for the environment chosen in the top bar, links to the pages in Altinn
to test, and the test or issue the data comes from. The data drifts, so the
source is where to check it.

It is plain HTML, JavaScript and CSS, with
[Designsystemet](https://designsystemet.no) and its Altinn theme from a CDN
(`@digdir/designsystemet-css`, `@digdir/designsystemet-theme` and
`@digdir/designsystemet-web`, the framework-independent web components, not
React), and has no
build step: the files in this folder are what the browser gets. It is
independent of testudo, and can be served by any static web server.

| File | Contents |
| --- | --- |
| `index.html` | The page. |
| `style.css` | What Designsystemet does not do: the type scale, the top bar with the turtle, and testudo's own colours. |
| `app.js` | Starts the page, and runs a search with the other modules. |
| `api.js` | Talks to testudo serve: reads its address from `config.json`, and calls `GET /options` and the find endpoints. |
| `form.js` | The form: fills it with the choices, shows the fields that apply, and turns it into query parameters. |
| `command.js` | The `testudo find` command that does the same as the form. |
| `result.js` | The result: the status line, the table or JSON, the roles in an organization when its row is opened, errors, Copy and Download. |
| `roles.js` | The roles in an organization as cards, from `GET /find/roles` in JSON. |
| `links.js` | Links to Altinn, such as the vergemål in Access Management, for each environment. |
| `icons.js` | Icons from Bootstrap Icons, inlined as SVG. |
| `columns.js` | The page's names for the columns, such as Fødselsnummer for `personIdentifier`, and the columns checked at first. |
| `verge-packages.js` | The names of the vergefullmakter as Altinn shows them, the names of their access packages from altinn-auth. |
| `special.js` | The Spesial-caser tab: the cases as cards for the chosen environment. |
| `special-cases.js` | The special cases: test subjects testudo cannot search for, such as persons who can act on behalf of many, copied from the tests in this repository, with links to Altinn and to their source. |
| `csv.js` | Parses the CSV from testudo serve. |
| `config.json` | `apiUrl`, the address of testudo serve. The one here is for testudo serve on your own machine. |

## How it talks to testudo serve

The page calls testudo serve from the browser, at the address in `apiUrl`. It
asks `GET /options` for the environments, columns and lists in the form, so it
offers what the endpoints accept without repeating the lists.

The page and testudo serve are on different origins, so the browser only lets
the page read the responses when testudo serve allows the page's origin with
`--cors-origin`. When it does not, or when testudo serve is down, the page says
so and names the flag.

## Run it on your own machine

Start testudo serve, from the full build, and allow the page:

```bash
testudo serve --cors-origin http://localhost:8081
```

Serve this folder, from the root of the repository:

```bash
npm run serve:testudo-web
```

Open <http://localhost:8081>. Changes to the files show when you reload the page.

## Deploy

Deploy the folder as it is, with no build. Before you deploy:

1. Write the address of testudo serve into `config.json`, for example
   `{"apiUrl": "https://testudo-api.example.net"}`.
2. Start testudo serve with the page's address, for example
   `--cors-origin https://testudo.example.net`. It must be exactly what
   the browser shows, scheme and host, without a trailing slash.

> [!WARNING]
> The page runs in the browser, so the browser must reach testudo serve
> directly. testudo serve answers anyone who can reach it, with its keys, and
> `--cors-origin` only decides which pages may read the answers; it does not
> stop anyone from calling it. Keep testudo serve on a network only your team
> can reach, or put sign-in in front of it, before you deploy the page.
