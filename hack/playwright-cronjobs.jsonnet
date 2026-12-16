// The runner image, pinned by digest, from the workflow that built it.
local image = std.extVar('image');

// The address of the reports in each environment of the Static Web App
// playwright-reports, from the workflow, which reads them from Azure: prod in
// production, and every other environment in the preview environment of its
// name. infra/playwright-reports makes the preview environments.
local reportUrls = std.parseJson(std.extVar('report_urls'));

local reportUrl(environment) =
  assert std.objectHas(reportUrls, environment) :
         'The Static Web App playwright-reports has no environment for ' + environment
         + '. Add it to preview_environments in infra/playwright-reports.';
  reportUrls[environment];

local jobs = [
  /*
  {
    name: 'playwright-at22',
    schedule: '0 * * * *',
    environment: 'at22',
    slackAlertsDefault: 'none',
  },
  */
  {
    name: 'playwright-at23',
    schedule: '*/15 * * * *',
    environment: 'at23',
    slackAlertsDefault: 'none',
  },
  {
    name: 'playwright-tt02',
    schedule: '*/15 * * * *',
    environment: 'tt02',
    slackAlertsDefault: 'none',
  },
  {
    name: 'playwright-prod',
    schedule: '*/5 * * * *',
    environment: 'prod',
    slackAlertsDefault: 'test-failures,run-errors',
  },
];

local playwrightTestdataVolume = {
  name: 'playwright-testdata',
  projected: {
    sources: [
      {
        secret: {
          name: 'daglig-leder-prod',
          items: [
            {
              key: 'dagligLeder.csv',
              path: 'dagligLeder/prod.csv',
            },
          ],
        },
      },
      {
        secret: {
          name: 'privat-person-uten-virksomhet-prod',
          items: [
            {
              key: 'privatPersonUtenVirksomhet.csv',
              path: 'privatPersonUtenVirksomhet/prod.csv',
            },
          ],
        },
      },
    ],
  },
};

local testdataContainerMixin = {
  volumeMounts+: [
    {
      name: 'playwright-testdata',
      mountPath: '/home/playwright/testdata',
      readOnly: true,
    },
  ],

  env+: [
    {
      name: 'TEST_DATA_PATH',
      value: '/home/playwright/testdata',
    },
  ],
};

local testdataPodMixin = {
  volumes+: [
    playwrightTestdataVolume,
  ],
};

// Slack alerts. Which outcomes are sent is SLACK_ALERTS in the ConfigMap
// playwright-alerts-<environment>, set by the "Playwright Slack alerts"
// workflow. Without the ConfigMap, slackAlertsDefault applies. See
// infra/playwright/run-playwright-tests.sh for the outcomes.
local slackMixin(environment, slackAlertsDefault) = {
  envFrom+: [
    {
      configMapRef: {
        name: 'playwright-alerts-' + environment,
        optional: true,
      },
    },
  ],

  env+: [
    {
      name: 'SLACK_ALERTS_DEFAULT',
      value: slackAlertsDefault,
    },
    {
      name: 'SLACK_WEBHOOK_URL',
      valueFrom: {
        secretKeyRef: {
          name: 'testsenteret-alerts',
          key: 'SLACK_WEBHOOK_URL',
        },
      },
    },
  ],
};


local cronJob(
  name,
  schedule,
  environment,
  slackAlertsDefault,
      ) =
  local url = reportUrl(environment);
  local containerBase = {
    name: 'playwright',
    image: image,

    args: [environment],

    resources: {
      requests: {
        cpu: 4,
        memory: '8000Mi',
      },
    },

    env: [
      {
        name: 'APP_TOKEN',
        valueFrom: {
          secretKeyRef: {
            name: 'swa-app-token',
            key: 'APP_TOKEN',
          },
        },
      },
      {
        name: 'REPORT_URL',
        value: url,
      },
      {
        name: 'PLAYWRIGHT_HTML_OPEN',
        value: 'never',
      },
      {
        name: 'PLAYWRIGHT_HTML_ATTACHMENTS_BASE_URL',
        value: url + '/api/attachments/',
      },
      {
        name: 'PLAYWRIGHT_JUNIT_OUTPUT_NAME',
        value: 'test-results.xml',
      },
    ],

    envFrom: [
      {
        configMapRef: {
          name: 'deploy-environments-' + environment,
        },
      },
      {
        secretRef: {
          name: 'playwright-user-' + environment,
        },
      },
      {
        secretRef: {
          name: 'token-generator-creds',  // TODO: This won't work in prod..
        },
      },
    ],
  };

  local container =
    containerBase
    + (if environment == 'prod' then testdataContainerMixin else {})
    + slackMixin(environment, slackAlertsDefault);

  local volumes = if environment == 'prod' then testdataPodMixin.volumes else [];
  {
    apiVersion: 'batch/v1',
    kind: 'CronJob',

    metadata: {
      name: name,
      namespace: 'playwright',
    },

    spec: {
      schedule: schedule,
      concurrencyPolicy: 'Forbid',
      successfulJobsHistoryLimit: 3,
      failedJobsHistoryLimit: 3,

      jobTemplate: {
        spec: {
          template: {
            metadata: {
              labels: {
                testrunner: name,
                'azure.workload.identity/use': 'true',
              },
            },

            spec: {
              restartPolicy: 'Never',

              serviceAccountName: 'playwright-reporter-sa',

              nodeSelector: {
                'kubernetes.azure.com/scalesetpriority': 'spot',
                spot8cpu28gbmem: 'true',
              },

              tolerations: [
                {
                  effect: 'NoSchedule',
                  key: 'kubernetes.azure.com/scalesetpriority',
                  operator: 'Equal',
                  value: 'spot',
                },
              ],

              containers: [
                container,
              ],

              volumes: volumes,
            },
          },
        },
      },
    },
  };


{
  [job.name + '.json']:
    cronJob(
      job.name,
      job.schedule,
      job.environment,
      job.slackAlertsDefault,
    )
  for job in jobs
}
