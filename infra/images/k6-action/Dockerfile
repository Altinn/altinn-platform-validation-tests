# testudo, k6, kubectl and git: what a CronJob needs to make the manifests for
# a config file under K6/ with `testudo k6 generate` and apply them. k6 comes
# from our k6 image, since `k6 archive` needs the extensions the tests import,
# and testudo from our testudo image. Build those first and give them as
# K6_IMAGE and TESTUDO_IMAGE:
#
#   docker build -t k6 infra/images/k6
#   docker build -f infra/images/testudo/Dockerfile -t testudo helpers/testudo
#   docker build --build-arg K6_IMAGE=k6 --build-arg TESTUDO_IMAGE=testudo -t k6-action infra/images/k6-action

ARG K6_IMAGE=altinnplatformvalidationtests.azurecr.io/k6:latest
ARG TESTUDO_IMAGE=altinnplatformvalidationtests.azurecr.io/testudo:latest

FROM ${K6_IMAGE} AS k6
FROM ${TESTUDO_IMAGE} AS testudo

FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc
RUN apk upgrade --no-cache && \
    apk add --no-cache git && \
    adduser -D -u 12345 k6-action && \
    install -d -o k6-action -g k6-action /workspace
COPY --from=registry.k8s.io/kubectl:v1.37.3@sha256:82f06779a0dcd86225ffdb96c005418b9716093a39907a5ecf686d7a22e6b788 /bin/kubectl /usr/local/bin/kubectl
COPY --from=k6 /usr/bin/k6 /usr/bin/k6
COPY --from=testudo /usr/local/bin/testudo /usr/local/bin/testudo
# uid 12345. A pod with runAsNonRoot: true must also set runAsUser: 12345,
# since Kubernetes cannot check a user name.
USER k6-action
WORKDIR /workspace
CMD ["testudo", "--help"]
