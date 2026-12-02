# testudo (the full build), to run `testudo serve` in Kubernetes. The k6-action
# image takes testudo from it. The build context is helpers/testudo:
#
#   docker build -f infra/images/testudo/Dockerfile -t testudo helpers/testudo
#   docker run --rm -p 8080:8080 -e MASKINPORTEN_CLIENT_ID=... testudo
#
# By default it runs `testudo serve --addr :8080`. The configuration comes from
# environment variables, or from a file given with --config, for example a
# mounted secret: `serve --addr :8080 --config /config/testudo.yaml`. See
# Configuration in helpers/testudo/README.md.

FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /testudo .

FROM gcr.io/distroless/static:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3
COPY --from=build /testudo /usr/local/bin/testudo
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/testudo"]
CMD ["serve", "--addr", ":8080"]
