#!/usr/bin/env bash
set -euo pipefail

ENVIRONMENT="${1:?Environment must be provided}"

# Which outcomes are sent to Slack, separated by commas: test-failures,
# run-errors, success, or none. SLACK_ALERTS comes from the ConfigMap
# playwright-alerts-<environment>, set by the "Playwright Slack alerts"
# workflow. Without it, the CronJob's SLACK_ALERTS_DEFAULT applies.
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

git clone https://github.com/Altinn/altinn-platform-validation-tests.git
cd altinn-platform-validation-tests/playwright

npm install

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
    "https://playwrightartifacts6546.blob.core.windows.net/playwright-artifacts" \
    >/dev/null 2>&1 \
    && echo "AzCopy succeeded" \
    || echo "AzCopy failed"

rm -rf playwright-report/data/

npx -y @azure/static-web-apps-cli deploy \
    --app-location "./playwright-report" \
    --deployment-token "$APP_TOKEN" \
    --subscription-id "$SUBSCRIPTION_ID" \
    --resource-group playwright-rg \
    --app-name playwright-reports-webapp \
    --swa-config-location /etc/swa-config/ \
    --env "$ENVIRONMENT" \
    --verbose silly --print-config

if [ "$metrics_exit" -eq 53 ]; then
    send_slack_alert "Playwright tests failed in $ENVIRONMENT, report in: $REPORT_URL" test-failures
else
    send_slack_alert "Playwright tests did not run in $ENVIRONMENT (exit code $playwright_exit), report in: $REPORT_URL" run-errors
fi

else
    echo "All Playwright Tests ran successfully."
    send_slack_alert "Playwright tests passed in $ENVIRONMENT." success
fi