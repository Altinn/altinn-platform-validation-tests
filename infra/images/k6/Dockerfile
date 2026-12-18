# k6 with the extensions the tests use (k6/x/dns, k6/x/tls). The k6 operator
# runs the API tests in it, and the k6-browser and k6-action images take their
# k6 from it.
#
#   docker build -t k6 infra/images/k6
#
# The k6 version is the tag of grafana/k6 below, and k6 is built with that
# version. infra/images/k6-browser/Dockerfile must use the same version.

FROM grafana/k6:2.4.0@sha256:d41bb79cd8de5a7ad619b53570e3712633e8bff0937010a5c6c57a4747e7a276 AS release

FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS xk6
ARG TARGETARCH
# renovate: datasource=github-releases depName=grafana/xk6 extractVersion=^v(?<version>.*)$
ARG XK6_VERSION=1.5.1
# renovate: datasource=github-releases depName=grafana/xk6-dns extractVersion=^v(?<version>.*)$
ARG XK6_DNS_VERSION=1.2.2
# renovate: datasource=github-releases depName=grafana/xk6-tls extractVersion=^v(?<version>.*)$
ARG XK6_TLS_VERSION=0.3.3

# xk6 runs git when it builds k6.
RUN apk add --no-cache git && \
    go install "go.k6.io/xk6/cmd/xk6@v${XK6_VERSION}"

COPY --from=release /usr/bin/k6 /tmp/k6-release
RUN xk6 build "$(/tmp/k6-release version | awk 'NR == 1 { print $2 }')" \
      --arch "$TARGETARCH" \
      --with "github.com/grafana/xk6-dns@v${XK6_DNS_VERSION}" \
      --with "github.com/grafana/xk6-tls@v${XK6_TLS_VERSION}" \
      --output /k6 && \
    /k6 version

FROM release
COPY --from=xk6 /k6 /usr/bin/k6
USER root
RUN apk upgrade --no-cache
# k6 is the user in Grafana's image, uid 12345. A pod with runAsNonRoot: true
# must also set runAsUser: 12345, since Kubernetes cannot check a user name.
USER k6
