#!/usr/bin/env bash
set -euo pipefail

DIST_DIRECTORY=".dist"

rm -rf "$DIST_DIRECTORY"
mkdir -p "$DIST_DIRECTORY"

# The runner image, for example
# altinnplatformvalidationtests.azurecr.io/custom-playwright-runner@sha256:...
IMAGE="${1:?The runner image must be given}"

jsonnet --ext-str "image=$IMAGE" \
        -m "$DIST_DIRECTORY" ./hack/playwright-cronjobs.jsonnet

for file in "$DIST_DIRECTORY"/*.json; do
  yq -p json -o yaml '.' "$file" > "${file%.json}.yaml"
  rm "$file"
done
