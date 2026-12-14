# Swagger docs
[helpers/testudo/openapi.json](../../../helpers/testudo/openapi.json), the
OpenAPI document of testudo serve. testudo serve also serves it at
`GET /openapi.json`.

The client calls testudo serve in the k6 cluster,
`http://testudo.testudo.svc.cluster.local`, unless it is given another base
URL. Use that one in the tests, not the container app behind the testudo web
page. On your own machine, run `testudo serve` and give `http://localhost:8080`.

`testudo.types.js` is made from the OpenAPI document by `make openapi` in
[helpers/testudo](../../../helpers/testudo/README.md#openapi). Do not edit it:
change testudo and run `make openapi` again.
