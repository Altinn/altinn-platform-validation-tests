#!/usr/bin/env bash
set -euo pipefail

DIST_DIRECTORY=".dist"

rm -rf "$DIST_DIRECTORY"
mkdir -p "$DIST_DIRECTORY"

# The runner image, for example
# altinnplatformvalidationtests.azurecr.io/custom-playwright-runner@sha256:...
IMAGE="${1:?The runner image must be given}"

# The address of the reports in each environment, as JSON, for example
# {"prod":"https://<host>","at23":"https://<host>"}. The workflow reads them
# from the Static Web App playwright-reports.
REPORT_URLS="${2:?The report URLs must be given}"

jsonnet --ext-str "image=$IMAGE" \
        --ext-str "report_urls=$REPORT_URLS" \
        -m "$DIST_DIRECTORY" ./hack/playwright-cronjobs.jsonnet

for file in "$DIST_DIRECTORY"/*.json; do
  yq -p json -o yaml '.' "$file" > "${file%.json}.yaml"
  rm "$file"
done
