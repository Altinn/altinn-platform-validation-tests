# Swagger docs
[`helpers/detect-new-swagger-versions/.swagger/testudo.json`](../../../helpers/detect-new-swagger-versions/.swagger/testudo.json),
the OpenAPI document of testudo serve. No environment publishes it, so a copy is
kept with the other APIs' documents, as for the Access Management BFF. testudo
serve also serves it at `GET /openapi.json`.

The client calls testudo serve in the k6 cluster,
`http://testudo.testudo.svc.cluster.local`, unless it is given another base
URL. Use that one in the tests, not the container app behind the testudo web
page. On your own machine, run `testudo serve` and give `http://localhost:8080`.

swag makes the document from the code of testudo serve, and `make openapi` in
[helpers/testudo](../../../helpers/testudo/README.md#openapi) writes it, its
copy and `testudo.types.js`. Do not edit them: change testudo and run
`make openapi` again. testudo's tests fail when any of them is out of date.
