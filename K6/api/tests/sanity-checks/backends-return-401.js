import { check } from "k6";
import http from "k6/http";

// The apps behind the Static Web Apps, at their own addresses. Linking an app to
// its Static Web App turns on sign-in for it, outside Terraform, so it answers only
// requests that come through the Static Web App. Anything but 401 means anyone who
// finds the address gets in: the report servers serve every file of the Playwright
// reports, and testudo serve finds test data.
//
// A container app's address is its name followed by the default domain of the
// Container Apps environment, `terraform output default_domain` in
// infra/container-apps.
const containerAppsDomain = "whitehill-514a6ef0.norwayeast.azurecontainerapps.io";
const attachment = "0000ecd9bcc152401e6892e036ec2d6cf0d0260b.png";

const urls = [
    // The Playwright report servers, infra/playwright-reports.
    `https://playwright-report-server.${containerAppsDomain}/api/attachments/${attachment}`,
    `https://playwright-report-server-at23.${containerAppsDomain}/api/attachments/${attachment}`,
    `https://playwright-report-server-tt02.${containerAppsDomain}/api/attachments/${attachment}`,
    // testudo serve behind the testudo web page, infra/testudo-web.
    `https://testudo.${containerAppsDomain}/api/find/persons`,
    // The function apps the Playwright reports used before, until they are deleted.
    `https://playwright-artifacts-function-app-at22.azurewebsites.net/api/getreport/${attachment}`,
    `https://playwright-artifacts-function-app-at23.azurewebsites.net/api/getreport/${attachment}`,
    `https://playwright-artifacts-function-app-tt02.azurewebsites.net/api/getreport/${attachment}`,
    `https://playwright-artifacts-function-app.azurewebsites.net/api/getreport/${attachment}`,
];

export default function () {
    for (const url of urls) {
        // The container apps scale to zero, and sign-in runs inside a replica, so the
        // request waits for one to start, which can take more than 10 seconds. The
        // replica then runs for the 300-second cooldown, at a few dollars a month per
        // app at this test's schedule. That is accepted: it is what is checked.
        const res = http.get(url, { timeout: "60s" });

        const ok = check(res, { "unauthenticated request returns 401": (r) => r.status === 401 });
        if (!ok) {
            console.error(`GET ${url} returned ${res.status}${res.error ? `: ${res.error}` : ""}`);
        }
    }
}
