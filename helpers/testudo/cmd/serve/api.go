package serve

// The general API info of the OpenAPI document, which swag reads from this
// file: see openapi.go. swag takes the last @description in the file as the
// API's, so this file has no other comments for swag.

// @title					testudo serve
// @version				1
// @description			Test persons and organizations that exist both in Tenor and in Altinn Register, for the tests in altinn-platform-validation-tests. The find endpoints are the find commands of testudo, with their flags as query parameters with the same names and values. The document is made from the code of testudo serve, which serves it at GET /openapi.json.
// @tag.name				Find
// @tag.description		Test data from Tenor and Register.
// @tag.name				Options
// @tag.description		The choices of the web page.
// @tag.name				Metrics
// @tag.description		Metrics for Prometheus.
// @tag.name				OpenAPI
// @tag.description		This document.
// @externalDocs.description	testudo's README, with the commands the find endpoints are.
// @externalDocs.url			https://github.com/Altinn/altinn-platform-validation-tests/blob/main/helpers/testudo/README.md
// @servers.url			http://testudo.testudo.svc.cluster.local
// @servers.description	testudo serve in the k6 cluster (infra/k8s/testudo), which the K6 tests use. It is only reachable inside the cluster.
