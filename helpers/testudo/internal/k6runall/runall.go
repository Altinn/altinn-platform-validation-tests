// Package k6runall runs the run-all.js of one or more folders under K6/ in
// the k6 cluster, and makes a summary of the results, for testudo k6 run-all.
//
// A run-all.js runs every test in its folder once. Each one exports the
// handleSummary in K6/summary.js, which prints the usual k6 summary and then
// one line with the checks, the thresholds and the HTTP requests as JSON.
// testudo reads that line from the logs of the runner pod, and prints its own
// report when all the folders have run.
package k6runall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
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

// Runner runs the run-all.js of each of Folders in the k6 cluster, one after
// the other.
type Runner struct {
	// Folders are the folders whose run-all.js is run, from the current
	// folder. A path to a run-all.js is taken as its folder.
	Folders []string
	// K6Args are extra arguments for k6.
	K6Args []string
	// Environment is one of k6manifest.Environments.
	Environment string
	// Namespace is the namespace of the tests. Empty means the namespace
	// of the config files in each folder.
	Namespace string
	// Secrets are given to the tests besides the secrets of the config
	// files in each folder and the token generator credentials.
	Secrets []string
	Kubectl k6manifest.Kubectl
	// WorkDirectory gets a folder for each run-all.js, with the k6 archive
	// and the manifests. It is emptied first.
	WorkDirectory string
	// Timeout is how long to wait for each run-all.js. Zero means no limit.
	Timeout time.Duration
	// PollInterval is how often to ask for the stage of the TestRun. Zero
	// means every 10 seconds.
	PollInterval time.Duration
	// Out gets the progress and the logs of the runner pods. Nil means
	// io.Discard.
	Out io.Writer
	// Now is the time, for the TestRun names. Nil means time.Now.
	Now func() time.Time
}

// Report is the result of a run of testudo k6 run-all.
type Report struct {
	// Environment is the environment the tests ran in.
	Environment string
	Results     []Result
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
	// Namespace and TestRun are where it ran.
	Namespace, TestRun string
	// Summary is the summary the run-all.js printed, or nil when there is
	// none.
	Summary *Summary
	// Err is why the TestRun could not be made, or why it failed.
	Err error
	// Duration is how long the run took, from start to end.
	Duration time.Duration
}

// Passed reports whether the run-all.js ran, at least one check ran, every
// check passed and every threshold held.
func (r Result) Passed() bool { return len(r.Problems()) == 0 }

// Problems are why the run-all.js failed, or nothing when it passed.
func (r Result) Problems() []string {
	var p []string
	if r.Err != nil {
		p = append(p, r.Err.Error())
	}
	switch s := r.Summary; {
	case s == nil:
		p = append(p, fmt.Sprintf("k6 printed no summary; check that %s/%s exports handleSummary from K6/summary.js, and see the output above", r.Folder, RunAllFile))
	case len(s.Checks) == 0:
		// Setup failed, or the tests stopped before their first check.
		p = append(p, "no check ran; see the log above")
	default:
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
	return p
}

// folder is a folder to run.
type folder struct {
	// path is the folder as given, and display as it is shown.
	path, display string
	// id names its folder in the work directory.
	id        string
	namespace string
	secrets   []string
}

// Run runs the run-all.js of each folder and returns the report. The
// folders and their namespaces are checked before any test runs, and an
// error there is returned without a report. A run-all.js that fails does not
// stop the others. When ctx is done, the folders not run yet are left out of
// the report.
func (r Runner) Run(ctx context.Context) (Report, error) {
	if r.Out == nil {
		r.Out = io.Discard
	}
	if r.Now == nil {
		r.Now = time.Now
	}
	if r.WorkDirectory == "" {
		return Report{}, fmt.Errorf("%w: WorkDirectory must be set", errs.Invalid)
	}
	if !slices.Contains(k6manifest.Environments, r.Environment) {
		return Report{}, fmt.Errorf("%w: the environment must be one of %s, got %q", errs.Invalid, strings.Join(k6manifest.Environments, ", "), r.Environment)
	}
	folders, err := r.folders()
	if err != nil {
		return Report{}, err
	}
	if err := r.settings(folders); err != nil {
		return Report{}, err
	}
	if err := os.RemoveAll(r.WorkDirectory); err != nil {
		return Report{}, err
	}

	report := Report{Environment: r.Environment}
	start := time.Now()
	for i, f := range folders {
		if ctx.Err() != nil {
			break
		}
		fmt.Fprintf(r.Out, "testudo: [%d/%d] %s/%s in %s, namespace %s\n", i+1, len(folders), f.display, RunAllFile, r.Environment, f.namespace)
		begin := time.Now()
		res := r.run(ctx, f)
		res.Duration = time.Since(begin)
		report.Results = append(report.Results, res)
	}
	report.Duration = time.Since(start)
	return report, ctx.Err()
}

// folders checks that each folder has a run-all.js, and names their folders
// in the work directory.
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

// settings finds the namespace and the secrets of each folder, from the
// config files in it.
func (r Runner) settings(folders []folder) error {
	var failed []error
	for i := range folders {
		f := &folders[i]
		s, err := k6manifest.ReadFolderSettings(f.path, r.Environment)
		if err != nil {
			failed = append(failed, err)
			continue
		}
		f.secrets = s.Secrets
		for _, secret := range r.Secrets {
			if !slices.Contains(f.secrets, secret) {
				f.secrets = append(f.secrets, secret)
			}
		}
		switch {
		case r.Namespace != "":
			f.namespace = r.Namespace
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

// run makes the manifests for the folder, applies them, waits until the
// TestRun has finished and reads the summary from the logs of the runner,
// which it prints while it runs.
func (r Runner) run(ctx context.Context, f folder) Result {
	res := Result{Folder: f.display, Namespace: f.namespace}
	dir := filepath.Join(r.WorkDirectory, f.id)
	var err error
	res.TestRun, err = k6manifest.WriteRunAll(k6manifest.RunAllTest{
		ID:             r.Environment + "-run-all-" + sanitize(f.display),
		Scope:          sanitize(filepath.Base(f.path)),
		Script:         filepath.Join(f.path, RunAllFile),
		TestFile:       f.display + "/" + RunAllFile,
		Environment:    r.Environment,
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
		Kubectl:      r.Kubectl,
		Out:          out,
		Follow:       true,
		Timeout:      r.Timeout,
		PollInterval: r.PollInterval,
	}
	res.Err = a.ApplyTest(ctx, dir)
	_ = out.Close()
	res.Summary, err = out.Summary()
	if err != nil {
		res.Err = errors.Join(res.Err, fmt.Errorf("could not read the summary: %w", err))
	}
	return res
}
