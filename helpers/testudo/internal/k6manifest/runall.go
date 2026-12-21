package k6manifest

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// tokenGeneratorSecret has the token generator credentials. Every test gets
// it, see SetDefaults.
const tokenGeneratorSecret = "token-generator-creds"

// RunAllTest is a run-all.js that testudo k6 run-all runs in the k6 cluster.
type RunAllTest struct {
	// ID is the test id, in the testid annotation and tag and in TESTID.
	ID string
	// Scope is TEST_SCOPE, and the test_scope annotation and tag.
	Scope string
	// Script is the path of the script that is archived and run: the one
	// testudo writes, which runs the run-all.js.
	Script string
	// TestFile is the path of the run-all.js from the root of the
	// repository, for TESTFILENAME.
	TestFile string
	// Environment is one of Environments.
	Environment string
	Namespace   string
	// Secrets are the secrets the runner gets as environment variables,
	// besides the token generator credentials, which it always gets. A
	// secret that does not exist in the namespace is left out, so the test
	// still starts.
	Secrets []string
	// K6Args are extra arguments for k6, e.g. "--vus 2 -e FOO=bar". Each
	// -e/--env KEY=VALUE is also set as an environment variable for the
	// test, as in k6 generate.
	K6Args string
	// GenerationTime is when the manifests are made: the timestamp in the
	// TestRun name and MANIFEST_GENERATION_TIMESTAMP.
	GenerationTime time.Time
}

// RunAllTestName is the test name of the TestRuns k6 run-all makes: TEST_NAME,
// and the test_name annotation and tag.
const RunAllTestName = "run-all"

// WriteRunAll makes the manifests that run t in the k6 cluster, in dir:
// archive.tar, the k6 archive of t.Script, and configmap.json and
// testrun.json, which Applier.ApplyTest applies. kubectl only reads the
// .json files, so dir may also hold the script. It returns the name of the
// TestRun, which is also its uniq_name label.
//
// The TestRun is made the way k6 generate makes the TestRun of a functional
// test, with one runner in the default node pool, but the metrics are not
// sent to Prometheus and the secrets are optional. The options of the test
// are its own: no load profile is added.
//
// k6 must be on PATH.
func WriteRunAll(t RunAllTest, dir string) (string, error) {
	var missing []string
	for name, value := range map[string]string{"ID": t.ID, "Script": t.Script, "Environment": t.Environment, "Namespace": t.Namespace} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return "", fmt.Errorf("%w: %s must be set", errs.Invalid, strings.Join(missing, ", "))
	}
	if !slices.Contains(Environments, t.Environment) {
		return "", fmt.Errorf("%w: unknown environment %q", errs.Invalid, t.Environment)
	}
	if t.GenerationTime.IsZero() {
		return "", errors.New("GenerationTime must be set")
	}
	cluster, err := loadK6Cluster()
	if err != nil {
		return "", err
	}

	timestamp := t.GenerationTime.UnixMilli()
	uniqName := testRunName(t.Environment, t.ID, timestamp)
	extraEnv := getEnvVarsFromCliArgs(t.K6Args)
	// The variables the archive gets, as in k6 generate, so code that reads
	// them when the script is loaded sees the same values when it is
	// archived as when it runs.
	archiveArgs := []string{
		"--env", "K6_NO_USAGE_REPORT=true",
		"--env", "ENVIRONMENT=" + t.Environment,
		"--env", "NAMESPACE=" + t.Namespace,
		"--env", "MANIFEST_GENERATION_TIMESTAMP=" + strconv.FormatInt(timestamp, 10),
		"--env", "TEST_SCOPE=" + t.Scope,
		"--env", "TESTID=" + t.ID,
		"--env", "TEST_NAME=" + RunAllTestName,
		"--env", "TESTFILENAME=" + t.TestFile,
	}
	for _, e := range extraEnv {
		archiveArgs = append(archiveArgs, "--env", *e.Name+"="+*e.Value)
	}

	// The generator writes to <directory>/<dirName>.
	parent, dirName := filepath.Dir(dir), filepath.Base(dir)
	g := K8sManifestGenerator{BuildDirectory: parent, DistDirectory: parent, CommandLineArgs: t.K6Args}
	if err := g.CallK6Archive(dirName, "", t.Script, archiveArgs); err != nil {
		return "", err
	}
	configMapName := "run-all-" + uniqName
	if err := g.writeConfigMap(dirName, configMapName, uniqName, timestamp, t.ID, RunAllTestName, t.Scope, t.Namespace, t.TestFile); err != nil {
		return "", err
	}

	secrets := []string{tokenGeneratorSecret}
	for _, s := range t.Secrets {
		if !slices.Contains(secrets, s) {
			secrets = append(secrets, s)
		}
	}
	memory, cpu := "200Mi", "250m"
	err = g.writeTestRun(testRunParameters{
		dirName:                     dirName,
		configMapName:               configMapName,
		uniqName:                    uniqName,
		testName:                    RunAllTestName,
		manifestGenerationTimestamp: strconv.FormatInt(timestamp, 10),
		namespace:                   t.Namespace,
		environment:                 t.Environment,
		parallelism:                 1,
		nodeType:                    "default",
		secretReferences:            secrets,
		extraEnvVars:                extraEnv,
		resources:                   &Resources{Requests: &Requests{Memory: &memory, Cpu: &cpu}},
		imageName:                   runnerImage,
		testid:                      t.ID,
		testScope:                   t.Scope,
		testFilename:                t.TestFile,
		noPrometheus:                true,
		optionalSecrets:             true,
	}, cluster)
	if err != nil {
		return "", err
	}
	return uniqName, nil
}

// FolderSettings are what the config files in a folder say about running its
// tests in the k6 cluster, for testudo k6 run-all.
type FolderSettings struct {
	// Namespaces are the namespaces of the config files, sorted. They
	// usually have one.
	Namespaces []string
	// Secrets are the secrets the tests in the config files get in the
	// environment, sorted, without the token generator credentials.
	Secrets []string
	// ConfigFiles are the config files that were read.
	ConfigFiles []string
}

// configFileNames are the names of the config files under K6/.
var configFileNames = []string{"functional.yaml", "smoke.yaml", "healthcheck.yaml", "breakpoint.yaml", "browser.yaml"}

// ReadFolderSettings reads the config files in folder and in the folders
// below it, and returns their namespaces and the secrets of their tests in
// environment, also of tests that are not enabled there. A config file that
// cannot be read is an error.
func ReadFolderSettings(folder, environment string) (FolderSettings, error) {
	var s FolderSettings
	var failed []error
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !slices.Contains(configFileNames, d.Name()) {
			return nil
		}
		cf, err := ReadConfigFile(path)
		if err != nil {
			failed = append(failed, err)
			return nil
		}
		s.ConfigFiles = append(s.ConfigFiles, path)
		if cf.Namespace != "" && !slices.Contains(s.Namespaces, cf.Namespace) {
			s.Namespaces = append(s.Namespaces, cf.Namespace)
		}
		for _, td := range cf.TestDefinitions {
			for _, c := range td.Contexts {
				if c.Environment != environment || c.TestRun == nil {
					continue
				}
				for _, secret := range c.TestRun.SecretReferences {
					if secret != nil && *secret != "" && *secret != tokenGeneratorSecret && !slices.Contains(s.Secrets, *secret) {
						s.Secrets = append(s.Secrets, *secret)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return FolderSettings{}, err
	}
	if len(failed) > 0 {
		return FolderSettings{}, errors.Join(failed...)
	}
	slices.Sort(s.Namespaces)
	slices.Sort(s.Secrets)
	return s, nil
}
