# testudo in Bruno

A [Bruno](https://www.usebruno.com/) collection for
[testudo serve](../testudo/README.md#api), the API that finds test persons and
organizations in Tenor and Register: every endpoint, and examples of what each
find endpoint can do. It's in Bruno's YAML format (OpenCollection), which Bruno
3 and newer read.

## Use it

1. Start testudo serve on `localhost:8080`, either testudo in the k6 cluster or
   your own:

   ```bash
   kubectl port-forward -n testudo service/testudo 8080:80
   testudo serve
   ```

   The port-forward needs `AltinnPlatform-K6-Cluster-Testudo-Users`, and your
   own testudo serve needs the keys in `~/.testudo.yaml`, see
   [Configuration](../testudo/README.md#configuration). The container app
   behind the testudo web page needs an Entra sign-in, so the collection doesn't
   call it.
2. In Bruno, open the collection: this folder, `helpers/testudo-bruno`.
3. Pick the environment: the Altinn environment testudo finds the test data
   in, which the requests send as `env`. AT23 is the default, as in testudo.

The collection's Docs tab, and each folder's and request's, say what they do.

| Folder | What's in it |
| --- | --- |
| `Persons` | `GET /find/persons`: every query parameter, then persons as JSON, with chosen columns, with names as text, by KQL, dead persons, and verges. |
| `Organizations` | `GET /find/organizations`: every query parameter, then organizations as JSON, by number, enkeltpersonforetak, by the roles of one person, underenheter, organizations with underenheter, and revisorer with their clients. |
| `Roles` | `GET /find/roles`: every query parameter, then the roles as JSON, and with who holds them. |
| `Service` | `GET /options`, `GET /openapi.json` and `GET /metrics`. |
| `environments` | `AT22`, `AT23`, `TT02` and `YT01`. |

In each find folder, the first request has every query parameter, with the
optional ones turned off: turn them on in the Params tab. The parameters have
the descriptions of the [OpenAPI document](../testudo/openapi.json).

Each environment has `altinnEnv`, the `env` parameter, and
`organisasjonsnummer`, an organization for the requests that take one. YT01 has
no organization yet: copy one from a request in `Organizations`. `baseUrl`,
`http://localhost:8080`, is a collection variable.

## Changing it

Change the requests in Bruno, which writes the files. Keep a request's name
and file name the same, and give the docs of a new one a line on what it finds.

The collection is outside `helpers/testudo`, so a change to it doesn't release
or deploy testudo.
