# testudo (the full build), to run `testudo serve` in Kubernetes. The k6-action
# image takes testudo from it. The build context is helpers/testudo:
#
#   docker build -f infra/images/testudo/Dockerfile -t testudo helpers/testudo
#   docker run --rm -p 8080:8080 -e MASKINPORTEN_CLIENT_ID=... testudo
#
# The build argument TAGS gives Go build tags. TAGS=server makes the
# testudo-server image, with the server build, which has serve and the find
# commands but not the other commands used in automation, for the container
# app behind the testudo web page:
#
#   docker build -f infra/images/testudo/Dockerfile --build-arg TAGS=server \
#     -t testudo-server helpers/testudo
#
# By default it runs `testudo serve --addr :8080`. The configuration comes from
# environment variables, or from a file given with --config, for example a
# mounted secret: `serve --addr :8080 --config /config/testudo.yaml`. See
# Configuration in helpers/testudo/README.md.

FROM gcr.io/distroless/static:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3 AS distroless

FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
# Empty for the full build.
ARG TAGS=""
RUN CGO_ENABLED=0 go build -tags "$TAGS" -trimpath -ldflags="-s -w" -o /testudo .

# distroless has no shell to add a user with, so the testudo user is added to a
# copy of its passwd and group files here.
COPY --from=distroless /etc/passwd /etc/group /users/
RUN echo 'testudo:x:10001:10001:testudo:/home/testudo:/sbin/nologin' >> /users/passwd && \
    echo 'testudo:x:10001:' >> /users/group && \
    mkdir -p /users/home/testudo

FROM distroless
COPY --from=build /users/passwd /users/group /etc/
COPY --from=build --chown=10001:10001 /users/home/testudo /home/testudo
COPY --from=build /testudo /usr/local/bin/testudo
ENV HOME=/home/testudo
# uid 10001. A pod with runAsNonRoot: true must also set runAsUser: 10001,
# since Kubernetes cannot check a user name.
USER testudo
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/testudo"]
CMD ["serve", "--addr", ":8080"]
