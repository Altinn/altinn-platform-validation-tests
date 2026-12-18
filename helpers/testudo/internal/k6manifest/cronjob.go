package k6manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// The schedules for config files without a schedule.
const (
	defaultFunctionalSchedule = "*/15 * * * *" // every 15 minutes
	defaultSmokeSchedule      = "0 * * * *"    // every hour
)

// The CronJob runs testudo in the cluster: it clones main, makes the
// manifests for the config file with testudo k6 generate and starts the tests
// with testudo k6 apply: all at once, or one at a time for a config file with
// run: sequential. Then the Job runs until the last test has finished.
//
// The image is ours, from infra/images/k6-action, with testudo, k6, kubectl
// and git. It is pinned to the commit tag of one build, a tag that is never
// moved, so the CronJobs get a newer testudo only when cronJobImage is moved
// to a newer tag and the CronJobs are applied again.
//
// A test testudo cannot make is left out of .dist/, so the tests it made are
// still applied, and the pod then fails with testudo's exit code, so the
// failure shows on the Job. So does a test that k6 apply reports as failed,
// one at a time, such as a TestRun in stage error. The Job is not retried (backoffLimit 0), since a
// retry would start the tests that were applied once more.
//
// --slack test is testudo's default, and what the generator in
// altinn-platform picks without GITHUB_REF=refs/heads/main, which the
// CronJobs do not set.
const (
	cronJobImage  = "altinnplatformvalidationtests.azurecr.io/k6-action:78545f3"
	cronJobScript = `git clone --depth 1 https://github.com/Altinn/altinn-platform-validation-tests.git && ` +
		`cd altinn-platform-validation-tests && ` +
		`{ testudo k6 generate --slack test "$INPUT_CONFIG_FILE"; generated=$?; ` +
		`testudo k6 apply && exit $generated; }`
)

// maxCronJobNameLength is the longest name a CronJob can have, since
// Kubernetes adds 11 characters to it for the names of its Jobs.
const maxCronJobNameLength = 52

// cronJobSchedule is the schedule for the config file at configPath: the one
// in the file, or else the default for the test type of the file. Breakpoint
// tests have no default, so they only get a CronJob with a schedule.
func cronJobSchedule(configPath string, cf *ConfigFile) string {
	if cf.Schedule != "" {
		return cf.Schedule
	}
	switch testTypeFromFileName(configPath) {
	case "smoke":
		return defaultSmokeSchedule
	case "breakpoint":
		return ""
	default: // functional (and healthcheck) and browser
		return defaultFunctionalSchedule
	}
}

// validSchedule reports whether s looks like a schedule Kubernetes accepts:
// five fields, or a macro such as @hourly.
func validSchedule(s string) bool {
	return strings.HasPrefix(s, "@") || len(strings.Fields(s)) == 5
}

// WriteCronJob writes the CronJob that runs the tests in the config file at
// configPath on its schedule, to <CronJobDirectory>/<file>.json. Nothing is
// written for a breakpoint config file without a schedule.
func (r K8sManifestGenerator) WriteCronJob(configPath string, cf *ConfigFile) error {
	schedule := cronJobSchedule(configPath, cf)
	if schedule == "" {
		return nil
	}
	if !validSchedule(schedule) {
		return fmt.Errorf("%w: %s: schedule %q is not a cron expression with five fields", errs.Invalid, configPath, schedule)
	}
	repoPath, err := r.repoPath(configPath)
	if err != nil {
		return err
	}
	b, err := manifestJSON(newCronJob(repoPath, cf.Namespace, schedule))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(r.CronJobDirectory, os.ModePerm); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.CronJobDirectory, cronJobFileName(repoPath)), b, 0644)
}

// repoPath is configPath relative to the root of the repository, the way
// `find ./K6` wrote it in hack/create_cronjobs.sh, which this replaced, e.g.
// ./K6/api/tests/portaler/smoke.yaml. The CronJob runs from the root of the
// repository, and its name and file name are made from this path.
func (r K8sManifestGenerator) repoPath(configPath string) (string, error) {
	root, err := filepath.Abs(r.RepoRootDirectory)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(configPath)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("%w: %s is not in the repository", errs.Invalid, configPath)
	}
	return "./" + filepath.ToSlash(rel), nil
}

// cronJobName is the name of the CronJob for the config file: the path below
// the team folder, with dashes, e.g. consent-functional. A name longer than
// Kubernetes allows loses its vowels. The names are the same as the ones
// hack/cronjob.jsonnet made, so testudo's CronJobs replaced those in the
// cluster instead of running next to them.
func cronJobName(repoPath, namespace string) string {
	name := strings.ReplaceAll(repoPath, namespace+"/", "")
	name = strings.ReplaceAll(name, "./K6/browser/", "")
	name = strings.ReplaceAll(name, "./K6/api/tests/", "")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, ".yaml", "")
	name = strings.ToLower(name)
	if len(name) > maxCronJobNameLength {
		name = strings.NewReplacer("a", "", "e", "", "i", "", "o", "", "u", "").Replace(name)
	}
	return name
}

// cronJobFileName is the file the CronJob is written to, e.g.
// K6_api_tests_portaler_smoke.json.
func cronJobFileName(repoPath string) string {
	name := strings.ReplaceAll(repoPath, ".yaml", "")
	name = strings.ReplaceAll(name, "./", "")
	return strings.ReplaceAll(name, "/", "_") + ".json"
}

func newCronJob(repoPath, namespace, schedule string) map[string]any {
	return map[string]any{
		"apiVersion": "batch/v1",
		"kind":       "CronJob",
		"metadata": map[string]any{
			"name":      cronJobName(repoPath, namespace),
			"namespace": namespace,
			"labels": map[string]any{
				"generated-by": generatedBy,
			},
		},
		"spec": map[string]any{
			"schedule":          schedule,
			"concurrencyPolicy": "Forbid",
			"jobTemplate": map[string]any{
				"spec": map[string]any{
					"backoffLimit": 0,
					"template": map[string]any{
						"spec": map[string]any{
							"serviceAccount": "k6",
							"containers": []any{
								map[string]any{
									"name":    "generate-manifests",
									"image":   cronJobImage,
									"command": []any{"/bin/sh"},
									"args":    []any{"-c", cronJobScript},
									"env": []any{
										map[string]any{"name": "INPUT_CONFIG_FILE", "value": repoPath},
									},
								},
							},
							"restartPolicy": "Never",
						},
					},
				},
			},
		},
	}
}
