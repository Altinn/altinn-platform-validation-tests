# testudo web

A web page for [testudo serve](../testudo/README.md#api): a form for finding
test persons and organizations, the result as a table (or JSON) with Copy and
Download, and the `testudo find` command that does the same.

It is plain HTML, JavaScript and CSS, with the CSS of
[Designsystemet](https://designsystemet.no) and its Digdir theme from a CDN,
and has no build step: the files in this folder are what the browser gets. It
is independent of testudo, and can be served by any static web server.

| File | Contents |
| --- | --- |
| `index.html` | The page. |
| `style.css` | What Designsystemet does not do. |
| `app.js` | Starts the page, and runs a search with the other modules. |
| `api.js` | Talks to testudo serve: reads its address from `config.json`, and calls `GET /options` and the find endpoints. |
| `form.js` | The form: fills it with the choices, shows the fields that apply, turns it into query parameters, and keeps it in the browser for the next visit and in the address of the page, so a link opens the same search. |
| `command.js` | The `testudo find` command that does the same as the form. |
| `result.js` | The result: the status line, the table or JSON, errors, Copy and Download, and copying a value or a column from the table. |
| `detail.js` | The detail panel: everything about one row of the table, looked up again as JSON by its identifier. |
| `clipboard.js` | Copies text, and says so in a toast. |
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
