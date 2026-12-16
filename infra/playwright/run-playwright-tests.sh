#!/usr/bin/env bash
set -euo pipefail

ENVIRONMENT="${1:?Environment must be provided}"

# Which failures are sent to Slack, separated by commas: test-failures,
# run-errors, or none. Passing runs are never sent. SLACK_ALERTS comes from
# the ConfigMap playwright-alerts-<environment>, set by the "Playwright Slack
# alerts" workflow. Without it, the CronJob's SLACK_ALERTS_DEFAULT applies.
SLACK_ALERTS="${SLACK_ALERTS:-${SLACK_ALERTS_DEFAULT:-none}}"

# slack_alert_enabled reports whether the outcome $1 is in SLACK_ALERTS.
slack_alert_enabled() {
    [[ ",${SLACK_ALERTS// /}," == *",$1,"* ]]
}

# send_slack_alert posts $1 to Slack, if the outcome $2 is to be sent and
# there is a webhook.
send_slack_alert() {
    if ! slack_alert_enabled "$2"; then
        echo "Slack alerts for $2 are off in $ENVIRONMENT (SLACK_ALERTS=$SLACK_ALERTS)."
        return
    fi
    if [ -z "${SLACK_WEBHOOK_URL:-}" ]; then
        echo "Slack alerts for $2 are on, but SLACK_WEBHOOK_URL is not set."
        return
    fi
    echo "Sending Slack notification..."
    curl \
        -s -X POST "$SLACK_WEBHOOK_URL" \
        -H 'Content-type: application/json' \
        --data "{\"text\":\"$1\"}"
}

# The tests and their packages are in the image, built from the commit the
# image was made from.
cd /home/playwright/playwright

set +e
npm run "test:${ENVIRONMENT}"
playwright_exit=$?

generateMetricsFromJunitReport
metrics_exit=$?
set -e

# 53 er "noen tester feilet". En exit-kode fra Playwright uten at metrics sier fra
# betyr at kjøringen aldri kom i gang, for eksempel en globalSetup som stoppet den.
# Da er rapporten tom, og tomt må ikke leses som grønt.

if [ "$metrics_exit" -eq 53 ] || [ "$playwright_exit" -ne 0 ]; then
echo "Not all Playwright Tests ran successfully, uploading the report..."

# export AZCOPY_AUTO_LOGIN_TYPE=DEVICE
az login --identity --only-show-errors --output none
azcopy login --login-type workload

azcopy cp \
    --log-level=ERROR \
    --recursive \
    "./playwright-report/data/*" \
    "https://playwrightreports6546.blob.core.windows.net/playwright-artifacts" \
    >/dev/null 2>&1 \
    && echo "AzCopy succeeded" \
    || echo "AzCopy failed"

rm -rf playwright-report/data/

# Every report is deployed with the sign-in of the Static Web App, from
# infra/playwright-reports/staticwebapp.config.json, which is in the image.
# Workload identity sets AZURE_TENANT_ID. The token is passed in the
# environment, and the log stays at its default level, since a more verbose
# one prints the token. An --env of prod deploys to production.
swa_config_dir=$(mktemp -d)
sed "s/__TENANT_ID__/${AZURE_TENANT_ID:?AZURE_TENANT_ID is set by workload identity}/" \
    /home/playwright/staticwebapp.config.json > "$swa_config_dir/staticwebapp.config.json"

SWA_CLI_DEPLOYMENT_TOKEN="$APP_TOKEN" npx -y @azure/static-web-apps-cli deploy \
    --app-location "./playwright-report" \
    --swa-config-location "$swa_config_dir" \
    --env "$ENVIRONMENT"

if [ "$metrics_exit" -eq 53 ]; then
    send_slack_alert "Playwright tests failed in $ENVIRONMENT, report in: $REPORT_URL" test-failures
else
    send_slack_alert "Playwright tests did not run in $ENVIRONMENT (exit code $playwright_exit), report in: $REPORT_URL" run-errors
fi

else
    echo "All Playwright Tests ran successfully."
fi