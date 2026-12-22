# testudo web

A web page for [testudo serve](../testudo/README.md#api): a form for finding
test persons and organizations, and who has the roles in an organization, the
result as a table (or JSON) with Copy and Download, and the `testudo find`
command that does the same. The navbar chooses what to find, and the address
says which, for example `#organizations`, so Back works and a mode can be
bookmarked.

Under Persons, Without roles in Enhetsregisteret finds persons who represent no
organization, as `--without-roles` does. A verge role finds verges instead,
with the person each role is from, as
[--verge](../testudo/README.md#verges) does. Under Organizations, no
unit type is chosen at first: that gives AS, or with a role, organizations of
every unit type that has it, as
[--role without --unit-type](../testudo/README.md#roles-without-a-unit-type)
does. Rolleinnehaver finds revisorer, regnskapsførere and the other
organizations that hold a role in another enhet, as
[--rolleinnehaver](../testudo/README.md#rolleinnehaver) does, and then Role
lists only the roles persons have in those organizations in Tenor. Exactly
these roles under Role gives a person with the chosen roles and no others, as
`--exact-roles` does.

Under Roles, each organization is a card with its unit type, place, næring,
when it was founded and its party in Register, followed by a card per role
group with who holds each role: fødselsnummer or organization number, date of
birth, user ID and party UUID, each with Copy, and tags for resigned, dead,
deleted and not in Register. For an organization that holds a role, such as
the regnskapsfører, a button shows its daglig leder. Random picks an AS that
exists in Register and shows its roles. The address has the organization
numbers and environment, for example `?organisasjonsnummer=310343013&env=tt02`, so a link
opens the same roles.

It is plain HTML, JavaScript and CSS, with Bootstrap from a CDN, and has no
build step: the files in this folder are what the browser gets. It is
independent of testudo, and can be served by any static web server.

| File | Contents |
| --- | --- |
| `index.html` | The page. |
| `style.css` | What Bootstrap does not do. |
| `app.js` | Starts the page, and runs a search with the other modules. |
| `api.js` | Talks to testudo serve: reads its address from `config.json`, calls `GET /options` and the find endpoints, and tells when a request waits for testudo serve to start. |
| `form.js` | The form: fills it with the choices, shows the fields that apply, and turns it into query parameters. |
| `command.js` | The `testudo find` command that does the same as the form. |
| `result.js` | The result: the status line, the table, JSON or role cards, errors, the notice that testudo serve is starting, Copy and Download. |
| `roles.js` | The roles in organizations as cards, from `GET /find/roles` in JSON. |
| `csv.js` | Parses the CSV from testudo serve. |
| `config.json` | `apiUrl`, the address of testudo serve. The one here is for testudo serve on your own machine; the deploy writes `/api` instead. |

## How it talks to testudo serve

The page calls testudo serve from the browser, at the address in `apiUrl`. It
asks `GET /options` for the environments, columns and lists in the form, so it
offers what the endpoints accept without repeating the lists.

On your own machine the page and testudo serve are on different origins, so
the browser only lets the page read the responses when testudo serve allows
the page's origin with `--cors-origin`. When it does not, or when testudo serve
is down, the page says so and names the flag.

Deployed, `apiUrl` is `/api`, on the page's own origin, and the Static Web App
passes the requests on to testudo serve. When a request fails there, the
sign-in has usually expired, and the page says to reload it.

Deployed, testudo serve also stops when nobody has used it for 5 minutes, and
the next request waits while it starts again. `GET /options` answers at once
when testudo serve runs, so the page waits for it to start with that: when it
loads the form, and before a find when testudo serve has not answered it for 5
minutes. When `GET /options` takes more than a second, the page says that
testudo serve is starting, until it answers. On your own machine testudo serve
does not stop, and the notice does not show.

## Run it on your own machine

Start testudo serve, from the full build, and allow the page:

```bash
testudo serve --cors-origin http://localhost:8081
```

Serve this folder, from this folder:

```bash
npm install
npm run serve
```

`npm run lint` checks the JavaScript.

Open <http://localhost:8081>. Changes to the files show when you reload the page.

## Deploy

The page files are deployed as they are, with no build: `index.html`,
`style.css`, `config.json` and the `.js` files. `package.json`,
`package-lock.json`, `eslint.config.mjs` and `node_modules` are only for
linting and serving the page locally, and are left out.

The [Deploy testudo](../../.github/workflows/deploy-testudo.yml) workflow
uploads the page files to an Azure Static Web App with Entra sign-in, and
testudo serve behind it at `/api`. It runs when the page changes on main. How
it is set up, and who may sign in, is in
[infra/testudo-web](../../infra/testudo-web/README.md).

To serve the page somewhere else, write the address of testudo serve into
`config.json`, for example `{"apiUrl": "https://testudo-api.example.net"}`, and
start testudo serve with the page's origin, for example
`--cors-origin https://testudo.example.net`: exactly what the browser shows,
scheme and host, without a trailing slash.

> [!WARNING]
> The page runs in the browser, so the browser must reach testudo serve
> directly. testudo serve answers anyone who can reach it, with its keys, and
> `--cors-origin` only decides which pages may read the answers; it does not
> stop anyone from calling it. Keep testudo serve on a network only your team
> can reach, or put sign-in in front of it, as the Static Web App does.
