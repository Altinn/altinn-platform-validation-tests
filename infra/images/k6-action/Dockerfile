# testudo, k6, kubectl and git: what a CronJob needs to make the manifests for
# a config file under K6/ with `testudo k6 generate` and apply them. k6 comes
# from our k6 image, since `k6 archive` needs the extensions the tests import.
#
# Build from the root of the repository, since it builds testudo from
# helpers/testudo, after the k6 image:
#
#   docker build -t k6 infra/images/k6
#   docker build --build-arg K6_IMAGE=k6 -f infra/images/k6-action/Dockerfile -t k6-action .

ARG K6_IMAGE=altinnplatformvalidationtests.azurecr.io/k6:latest

FROM ${K6_IMAGE} AS k6

# The full build of testudo, which has `k6 generate`.
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS testudo
WORKDIR /src
COPY helpers/testudo/go.mod helpers/testudo/go.sum ./
RUN go mod download
COPY helpers/testudo/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /testudo .

FROM alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
RUN apk upgrade --no-cache && \
    apk add --no-cache git && \
    adduser -D -u 12345 k6 && \
    install -d -o k6 -g k6 /workspace
COPY --from=registry.k8s.io/kubectl:v1.37.3@sha256:82f06779a0dcd86225ffdb96c005418b9716093a39907a5ecf686d7a22e6b788 /bin/kubectl /usr/local/bin/kubectl
COPY --from=k6 /usr/bin/k6 /usr/bin/k6
COPY --from=testudo /testudo /usr/local/bin/testudo
USER 12345
WORKDIR /workspace
CMD ["testudo", "--help"]
