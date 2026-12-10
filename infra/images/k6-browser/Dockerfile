# Grafana's k6 image with Chromium, with the k6 from our k6 image, for the
# browser tests. Build the k6 image first and give it as K6_IMAGE:
#
#   docker build -t k6 infra/images/k6
#   docker build --build-arg K6_IMAGE=k6 -t k6-browser infra/images/k6-browser
#
# The tag of grafana/k6 below must be the k6 version in
# infra/images/k6/Dockerfile. The build fails if it is not.

ARG K6_IMAGE=altinnplatformvalidationtests.azurecr.io/k6:latest

FROM ${K6_IMAGE} AS k6
FROM grafana/k6:2.4.0-with-browser@sha256:61192a56b64554ed96ef4c657cd936af5847a9335457299cf6d2d04122bb493a AS release

FROM release AS checked
COPY --from=k6 /usr/bin/k6 /tmp/k6
RUN release_version=$(k6 version | awk 'NR == 1 { print $2 }') && \
    our_version=$(/tmp/k6 version | awk 'NR == 1 { print $2 }') && \
    if [ "$release_version" != "$our_version" ]; then \
      echo "grafana/k6 with-browser is $release_version, but our k6 is $our_version. Use the same version in both Dockerfiles." >&2; \
      exit 1; \
    fi

FROM release
COPY --from=checked /tmp/k6 /usr/bin/k6
USER root
RUN apk upgrade --no-cache
# k6 is the user in Grafana's image, uid 12345. A pod with runAsNonRoot: true
# must also set runAsUser: 12345, since Kubernetes cannot check a user name.
USER k6
