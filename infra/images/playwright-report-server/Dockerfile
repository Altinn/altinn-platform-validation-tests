# The Playwright report server, which serves the files of the Playwright reports
# from blob storage to the Static Web App with the reports. The build context is
# helpers/playwright-report-server:
#
#   docker build -f infra/images/playwright-report-server/Dockerfile -t playwright-report-server helpers/playwright-report-server
#   docker run --rm -p 8080:8080 -e AZURE_STORAGE_ACCOUNT=... -e AZURE_STORAGE_KEY=... -e AZURE_STORAGE_CONTAINER=... playwright-report-server
#
# It listens on :8080. See helpers/playwright-report-server/README.md.

FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /report-server .

# distroless has the CA certificates for Blob Storage, and runs as the user
# nonroot.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3
COPY --from=build /report-server /usr/local/bin/report-server
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/report-server"]
