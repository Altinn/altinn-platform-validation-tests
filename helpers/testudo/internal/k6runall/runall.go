// Package k6runall runs the run-all.js of one or more folders under K6/, on
// this machine or in the k6 cluster, and makes a summary of the results, for
// testudo k6 run-all.
//
// A run-all.js runs every test in its folder once. testudo does not run it
// directly, but a script it writes, assets/entry.js, which runs it as it is
// and prints a summary in place of the k6 end-of-test summary: the checks,
// the thresholds, the HTTP requests and the errors. testudo reads the summary
// from the output of k6, or from the logs of the runner pod, and prints its
// own report when all the folders have run.
package k6runall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/k6manifest"
)

// RunAllFile is the script in each folder that runs every test in it.
const RunAllFile = "run-all.js"

// Runner runs the run-all.js of each of Folders, one after the other.
type Runner struct {
	// Folders are the folders whose run-all.js is run, from the current
	// folder. A path to a run-all.js is taken as its folder.
	Folders []string
	// K6Args are extra arguments for k6.
	K6Args []string
	// WorkDirectory gets a folder for each run, with the script testudo
	// writes, and in the k6 cluster the k6 archive and the manifests. It is
	// emptied first.
	WorkDirectory string
	// Kubernetes runs the tests in the k6 cluster. Nil runs them on this
	// machine.
	Kubernetes *Kubernetes
	// Out gets the progress and the output of k6 or of the runner pods.
	// ErrOut gets what k6 writes to stderr on this machine, such as the
	// log. Nil means io.Discard.
	Out, ErrOut io.Writer
	// Now is the time, for the TestRun names. Nil means time.Now.
	Now func() time.Time
}

// Kubernetes says how the tests run in the k6 cluster.
type Kubernetes struct {
	// Environment is one of k6manifest.Environments.
	Environment string
	// Namespace is the namespace of the tests. Empty means the namespace
	// of the config files in each folder.
	Namespace string
	// Secrets are given to the tests besides the secrets of the config
	// files in each folder and the token generator credentials.
	Secrets []string
	Kubectl k6manifest.Kubectl
	// Timeout is how long to wait for each run-all.js. Zero means no limit.
	Timeout time.Duration
	// PollInterval is how often to ask for the stage of the TestRun. Zero
	// means every 10 seconds.
	PollInterval time.Duration
}

// Report is the result of a run of testudo k6 run-all.
type Report struct {
	// Environment is the environment the tests ran in: the one given for
	// the k6 cluster, or ENVIRONMENT on this machine.
	Environment string
	// InKubernetes says the tests ran in the k6 cluster.
	InKubernetes bool
	Results      []Result
	// Duration is how long the whole run took.
	Duration time.Duration
}

// Failed is how many of the run-all.js failed.
func (r Report) Failed() int {
	n := 0
	for _, res := range r.Results {
		if !res.Passed() {
			n++
		}
	}
	return n
}

// Result is the result of one run-all.js.
type Result struct {
	// Folder is the folder of the run-all.js, as it is shown.
	Folder string
	// Namespace and TestRun are where it ran in the k6 cluster.
	Namespace, TestRun string
	// Summary is the summary the script printed, or nil when there is none.
	Summary *Summary
	// ExitCode is the exit code of k6 on this machine. In the k6 cluster it
	// is not known, and 0.
	ExitCode int
	// Err is why k6 could not run, or why the TestRun failed.
	Err error
	// Duration is how long the run took, from start to end.
	Duration time.Duration
}

// Passed reports whether the run-all.js ran, every check passed, every
// threshold held and no error stopped it.
func (r Result) Passed() bool { return len(r.Problems()) == 0 }

// Problems are why the run-all.js failed, or nothing when it passed.
func (r Result) Problems() []string {
	var p []string
	if r.Err != nil {
		p = append(p, r.Err.Error())
	}
	if r.Summary == nil {
		p = append(p, "k6 printed no summary; see its output above")
	} else {
		s := *r.Summary
		if n := s.SetupErrors(); n > 0 {
			p = append(p, "an error stopped setup, so no test ran; see the log above")
		}
		if n := s.IterationErrors(); n > 0 {
			p = append(p, fmt.Sprintf("an error stopped %s, so the tests after it did not run; see the log above", plural(n, "iteration")))
		}
		if n := s.TeardownErrors(); n > 0 {
			p = append(p, "an error stopped teardown; see the log above")
		}
		for _, c := range s.Checks {
			if c.Fails > 0 {
				p = append(p, fmt.Sprintf("check failed %d of %d times: %s", c.Fails, c.Passes+c.Fails, checkName(c)))
			}
		}
		for _, t := range s.Thresholds {
			if !t.OK {
				p = append(p, fmt.Sprintf("threshold crossed: %s %s", t.Metric, t.Threshold))
			}
		}
	}
	if r.ExitCode != 0 {
		p = append(p, fmt.Sprintf("k6 exited with code %d", r.ExitCode))
	}
	return p
}

// folder is a folder to run.
type folder struct {
	// path is the folder as given, and display as it is shown.
	path, display string
	// id names its folder in WorkDirectory.
	id string
	// namespace and secrets are for the k6 cluster.
	namespace string
	secrets   []string
}

// Run runs the run-all.js of each folder and returns the report. The
// folders and, for the k6 cluster, their namespaces are checked before any
// test runs, and an error there is returned without a report. A run-all.js
// that fails does not stop the others. When ctx is done, the folders not run
// yet are left out of the report.
func (r Runner) Run(ctx context.Context) (Report, error) {
	if r.Out == nil {
		r.Out = io.Discard
	}
	if r.ErrOut == nil {
		r.ErrOut = io.Discard
	}
	if r.Now == nil {
		r.Now = time.Now
	}
	if r.WorkDirectory == "" {
		return Report{}, fmt.Errorf("%w: WorkDirectory must be set", errs.Invalid)
	}
	folders, err := r.folders()
	if err != nil {
		return Report{}, err
	}
	report := Report{InKubernetes: r.Kubernetes != nil, Environment: os.Getenv("ENVIRONMENT")}
	if r.Kubernetes != nil {
		report.Environment = r.Kubernetes.Environment
		if err := r.Kubernetes.settings(folders); err != nil {
			return Report{}, err
		}
	}
	if err := os.RemoveAll(r.WorkDirectory); err != nil {
		return Report{}, err
	}

	start := time.Now()
	for i, f := range folders {
		if ctx.Err() != nil {
			break
		}
		where := ""
		if r.Kubernetes != nil {
			where = fmt.Sprintf(" in %s, namespace %s", r.Kubernetes.Environment, f.namespace)
		}
		fmt.Fprintf(r.Out, "testudo: [%d/%d] %s/%s%s\n", i+1, len(folders), f.display, RunAllFile, where)
		begin := time.Now()
		var res Result
		if r.Kubernetes != nil {
			res = r.runInKubernetes(ctx, f)
		} else {
			res = r.runLocally(ctx, f)
		}
		res.Folder = f.display
		res.Duration = time.Since(begin)
		report.Results = append(report.Results, res)
	}
	report.Duration = time.Since(start)
	return report, ctx.Err()
}

// folders checks that each folder has a run-all.js, and names their folders
// in WorkDirectory.
func (r Runner) folders() ([]folder, error) {
	if len(r.Folders) == 0 {
		return nil, fmt.Errorf("%w: no folders", errs.Invalid)
	}
	var folders []folder
	var failed []error
	for i, path := range r.Folders {
		if filepath.Base(path) == RunAllFile {
			path = filepath.Dir(path)
		}
		path = filepath.Clean(path)
		display := filepath.ToSlash(path)
		info, err := os.Stat(filepath.Join(path, RunAllFile))
		if err != nil || info.IsDir() {
			failed = append(failed, fmt.Errorf("%w: %s has no %s", errs.NotFound, display, RunAllFile))
			continue
		}
		f := folder{path: path, display: display, id: fmt.Sprintf("%d-%s", i+1, sanitize(display))}
		if slices.ContainsFunc(folders, func(o folder) bool { return o.path == f.path }) {
			failed = append(failed, fmt.Errorf("%w: %s is given more than once", errs.Invalid, display))
			continue
		}
		folders = append(folders, f)
	}
	return folders, errors.Join(failed...)
}

var notNameChars = regexp.MustCompile(`[^a-z0-9]+`)

// sanitize makes s fit in a Kubernetes name: lower case letters, digits and
// dashes, at most 40 characters, so the test id is not too long.
func sanitize(s string) string {
	s = strings.Trim(notNameChars.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[len(s)-40:], "-")
	}
	if s == "" {
		s = "run-all"
	}
	return s
}

// runLocally runs k6 on this machine, with the environment of testudo.
func (r Runner) runLocally(ctx context.Context, f folder) Result {
	dir := filepath.Join(r.WorkDirectory, f.id)
	script, err := writeEntry(dir, filepath.Join(f.path, RunAllFile))
	if err != nil {
		return Result{Err: err}
	}
	out := newSummaryWriter(r.Out)
	args := append(append([]string{"run"}, r.K6Args...), script)
	cmd := exec.CommandContext(ctx, "k6", args...)
	cmd.Stdout = out
	cmd.Stderr = r.ErrOut
	runErr := cmd.Run()
	_ = out.Close()

	res := Result{}
	res.Summary, err = out.Summary()
	if err != nil {
		res.Err = fmt.Errorf("could not read the summary: %w", err)
	}
	var exitErr *exec.ExitError
	switch {
	case errors.As(runErr, &exitErr):
		// Windows gives -1 as 4294967295.
		res.ExitCode = int(int32(exitErr.ExitCode()))
	case runErr != nil:
		res.Err = errors.Join(res.Err, fmt.Errorf("k6: %w", runErr))
	}
	return res
}

// settings finds the namespace and the secrets of each folder.
func (k *Kubernetes) settings(folders []folder) error {
	if !slices.Contains(k6manifest.Environments, k.Environment) {
		return fmt.Errorf("%w: the environment must be one of %s, got %q", errs.Invalid, strings.Join(k6manifest.Environments, ", "), k.Environment)
	}
	var failed []error
	for i := range folders {
		f := &folders[i]
		s, err := k6manifest.ReadFolderSettings(f.path, k.Environment)
		if err != nil {
			failed = append(failed, err)
			continue
		}
		f.secrets = s.Secrets
		for _, secret := range k.Secrets {
			if !slices.Contains(f.secrets, secret) {
				f.secrets = append(f.secrets, secret)
			}
		}
		switch {
		case k.Namespace != "":
			f.namespace = k.Namespace
		case len(s.Namespaces) == 1:
			f.namespace = s.Namespaces[0]
		case len(s.Namespaces) == 0:
			failed = append(failed, fmt.Errorf("%w: no config file in %s says which namespace its tests run in; give it with --namespace", errs.Invalid, f.display))
		default:
			failed = append(failed, fmt.Errorf("%w: the config files in %s have more than one namespace (%s); pick one with --namespace", errs.Invalid, f.display, strings.Join(s.Namespaces, ", ")))
		}
	}
	return errors.Join(failed...)
}

// runInKubernetes makes the manifests for the folder, applies them, waits
// until the TestRun has finished and reads the summary from the logs of the
// runner, which it prints while it runs.
func (r Runner) runInKubernetes(ctx context.Context, f folder) Result {
	k := r.Kubernetes
	res := Result{Namespace: f.namespace}
	dir := filepath.Join(r.WorkDirectory, f.id)
	script, err := writeEntry(dir, filepath.Join(f.path, RunAllFile))
	if err != nil {
		res.Err = err
		return res
	}
	res.TestRun, err = k6manifest.WriteRunAll(k6manifest.RunAllTest{
		ID:             k.Environment + "-run-all-" + sanitize(f.display),
		Scope:          sanitize(filepath.Base(f.path)),
		Script:         script,
		TestFile:       f.display + "/" + RunAllFile,
		Environment:    k.Environment,
		Namespace:      f.namespace,
		Secrets:        f.secrets,
		K6Args:         strings.Join(r.K6Args, " "),
		GenerationTime: r.Now(),
	}, dir)
	if err != nil {
		res.Err = err
		return res
	}
	fmt.Fprintf(r.Out, "testudo: applying TestRun %s in namespace %s\n", res.TestRun, f.namespace)

	out := newSummaryWriter(r.Out)
	a := k6manifest.Applier{
		Kubectl:      k.Kubectl,
		Out:          out,
		Follow:       true,
		Timeout:      k.Timeout,
		PollInterval: k.PollInterval,
	}
	res.Err = a.ApplyTest(ctx, dir)
	_ = out.Close()
	res.Summary, err = out.Summary()
	if res.Summary == nil && err == nil && ctx.Err() == nil {
		// Following the logs may have stopped early, or not started, so
		// they are read once more, without printing them again.
		logs := newSummaryWriter(nil)
		logErr := k.Kubectl(ctx, logs, "logs", "--tail=-1", "--namespace", f.namespace,
			"--selector", "uniq_name="+res.TestRun+",runner=true")
		_ = logs.Close()
		if logErr == nil {
			res.Summary, err = logs.Summary()
		}
	}
	if err != nil {
		res.Err = errors.Join(res.Err, fmt.Errorf("could not read the summary: %w", err))
	}
	return res
}

// plural is n and the word, with an s when n is not 1.
func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
