package k6manifest

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// RunMode is how testudo k6 apply starts the tests in a config file, set
// with run: in the file.
type RunMode string

const (
	// RunParallel applies all the tests at once, the way
	// kubectl apply -f .dist/ -R does. It is the default.
	RunParallel RunMode = "parallel"
	// RunSequential applies one test, waits until its TestRun has finished,
	// and then applies the next, in the order of the config file.
	RunSequential RunMode = "sequential"
)

// Valid reports whether m is one of the run modes. Empty means RunParallel.
func (m RunMode) Valid() bool {
	return m == "" || m == RunParallel || m == RunSequential
}

// The annotations on the TestRuns of a config file with run: sequential. The
// first says that the tests are applied one at a time, and the second the
// place of the test among the enabled tests in the file, counted from 1, so
// apply needs nothing but .dist/. They are not written for other files, so
// their TestRuns are the same as before run: existed.
const (
	runAnnotation   = "testudo/run"
	orderAnnotation = "testudo/order"
)

// The stages of a TestRun, in its status, that apply looks for. The k6
// operator sets them.
const (
	stageStarted  = "started"
	stageStopped  = "stopped"
	stageFinished = "finished"
	stageError    = "error"
)

// defaultPollInterval is how often apply asks for the stage of a TestRun
// when Applier.PollInterval is not set.
const defaultPollInterval = 10 * time.Second

// maxStageErrors is how many times in a row asking for the stage of a
// TestRun may fail before apply gives up on it. A single failure, such as a
// moment without a connection to the cluster, does not end the wait.
const maxStageErrors = 3

// Kubectl runs kubectl with args and writes what it prints to out. The error
// has what kubectl wrote to stderr.
type Kubectl func(ctx context.Context, out io.Writer, args ...string) error

// NewKubectl runs the kubectl on PATH, in the kubeconfig context kubeContext
// when it is not empty. kubectl is stopped when ctx is done.
func NewKubectl(kubeContext string) Kubectl {
	return func(ctx context.Context, out io.Writer, args ...string) error {
		if kubeContext != "" {
			args = append([]string{"--context", kubeContext}, args...)
		}
		var stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, "kubectl", args...)
		cmd.Stdout = out
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("kubectl %s: %w\n%s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
		}
		return nil
	}
}

// Applier applies the manifests testudo k6 generate wrote to DistDirectory,
// one folder for each test, and so starts the tests in the k6 cluster.
type Applier struct {
	DistDirectory string
	Kubectl       Kubectl
	// Out gets what kubectl prints, the progress, and with Follow the logs
	// of the tests. Nil means io.Discard.
	Out io.Writer
	// Sequential applies the tests one at a time also when their config
	// file does not say run: sequential.
	Sequential bool
	// Follow prints the logs of each test while it runs. The tests must be
	// applied one at a time.
	Follow bool
	// Timeout is how long apply waits for each test to finish when they are
	// applied one at a time. Zero means no limit.
	Timeout time.Duration
	// PollInterval is how often apply asks for the stage of the TestRun it
	// waits for. Zero means every 10 seconds.
	PollInterval time.Duration
}

// distTest is a test in DistDirectory, read from its testrun.json.
type distTest struct {
	// id is the test id, the name of its folder.
	id          string
	name        string
	namespace   string
	uniqName    string
	parallelism int
	sequential  bool
	// order is the place of the test in its config file, from the order
	// annotation, or math.MaxInt for a test without one.
	order int
}

// Apply applies the tests in DistDirectory. They are applied all at once,
// unless Sequential is set or their config file says run: sequential. Then
// each test is applied, in the order of the config file, when the one
// before it has finished, failed or not finished within Timeout. A test that
// fails does not stop the others: Apply returns their errors together, each
// with its test id.
func (a Applier) Apply(ctx context.Context) error {
	if a.Kubectl == nil {
		return fmt.Errorf("%w: Kubectl must be set", errs.Invalid)
	}
	if a.Out == nil {
		a.Out = io.Discard
	}
	tests, err := a.readTests()
	if err != nil {
		return err
	}
	sequential := a.Sequential || slices.ContainsFunc(tests, func(t distTest) bool { return t.sequential })
	if !sequential {
		if a.Follow {
			return fmt.Errorf("%w: the logs can only be followed when the tests are applied one at a time, with run: sequential in the config file or --sequential", errs.Invalid)
		}
		return a.Kubectl(ctx, a.Out, "apply", "--server-side", "-f", a.DistDirectory, "-R")
	}

	var failed []error
	for i, t := range tests {
		prefix := fmt.Sprintf("[%d/%d] %s:", i+1, len(tests), t.id)
		fmt.Fprintf(a.Out, "%s applying TestRun %s in %s\n", prefix, t.name, t.namespace)
		err := a.applyAndWait(ctx, t)
		if ctx.Err() != nil {
			// Stopped from outside, so the rest are not applied.
			return errors.Join(append(failed, fmt.Errorf("%s: %w", t.id, ctx.Err()))...)
		}
		if err != nil {
			fmt.Fprintf(a.Out, "%s failed: %v\n", prefix, err)
			failed = append(failed, fmt.Errorf("%s: %w", t.id, err))
			continue
		}
		fmt.Fprintf(a.Out, "%s finished\n", prefix)
	}
	return errors.Join(failed...)
}

// ApplyTest applies the one test in dir, a folder with a testrun.json and a
// configmap.json, and waits until its TestRun has finished, as Apply does
// for each test when they are applied one at a time. DistDirectory and
// Sequential are not used. With Follow, the logs of its runners are printed
// to Out.
func (a Applier) ApplyTest(ctx context.Context, dir string) error {
	if a.Kubectl == nil {
		return fmt.Errorf("%w: Kubectl must be set", errs.Invalid)
	}
	if a.Out == nil {
		a.Out = io.Discard
	}
	t, err := readDistTest(filepath.Join(dir, "testrun.json"))
	if err != nil {
		return err
	}
	a.DistDirectory, t.id = filepath.Dir(dir), filepath.Base(dir)
	return a.applyAndWait(ctx, t)
}

// readTests reads the TestRun of each test in DistDirectory, in the order
// of their config file. Tests without an order annotation come last, by
// test id.
func (a Applier) readTests() ([]distTest, error) {
	entries, err := os.ReadDir(a.DistDirectory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s does not exist; make the manifests with testudo k6 generate first", errs.NotFound, a.DistDirectory)
	}
	if err != nil {
		return nil, err
	}
	var tests []distTest
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		t, err := readDistTest(filepath.Join(a.DistDirectory, e.Name(), "testrun.json"))
		if err != nil {
			return nil, err
		}
		t.id = e.Name()
		tests = append(tests, t)
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("%w: no tests in %s", errs.NotFound, a.DistDirectory)
	}
	// ReadDir returns the folders by name, and the sort keeps that order
	// among tests with the same order.
	slices.SortStableFunc(tests, func(x, y distTest) int { return cmp.Compare(x.order, y.order) })
	return tests, nil
}

func readDistTest(path string) (distTest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return distTest{}, err
	}
	var tr struct {
		Metadata objectMeta `json:"metadata"`
		Spec     struct {
			Parallelism int `json:"parallelism"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(b, &tr); err != nil {
		return distTest{}, fmt.Errorf("%w: %s: %v", errs.Invalid, path, err)
	}
	t := distTest{
		name:        tr.Metadata.Name,
		namespace:   tr.Metadata.Namespace,
		uniqName:    tr.Metadata.Labels["uniq_name"],
		parallelism: tr.Spec.Parallelism,
		sequential:  tr.Metadata.Annotations[runAnnotation] == string(RunSequential),
		order:       math.MaxInt,
	}
	if t.name == "" || t.namespace == "" {
		return distTest{}, fmt.Errorf("%w: %s has no name or namespace", errs.Invalid, path)
	}
	if s, ok := tr.Metadata.Annotations[orderAnnotation]; ok {
		t.order, err = strconv.Atoi(s)
		if err != nil || t.order < 1 {
			return distTest{}, fmt.Errorf("%w: %s: the %s annotation must be a number from 1, got %q", errs.Invalid, path, orderAnnotation, s)
		}
	}
	return t, nil
}

// applyAndWait applies one test and waits until its TestRun has finished.
func (a Applier) applyAndWait(ctx context.Context, t distTest) error {
	if a.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, a.Timeout)
		defer cancel()
	}
	if err := a.Kubectl(ctx, a.Out, "apply", "--server-side", "-f", filepath.Join(a.DistDirectory, t.id)); err != nil {
		return a.timedOut(ctx, err, "")
	}
	return a.wait(ctx, t)
}

// wait asks for the stage of the TestRun until it is finished or error. With
// Follow, it prints the logs of the runners once they have started.
func (a Applier) wait(ctx context.Context, t distTest) error {
	interval := a.PollInterval
	if interval <= 0 {
		interval = defaultPollInterval
	}
	followed := !a.Follow
	stage, stageErrors := "", 0
	for {
		s, found, err := a.stage(ctx, t)
		switch {
		case err != nil:
			if ctx.Err() != nil {
				return a.timedOut(ctx, err, stage)
			}
			stageErrors++
			if stageErrors >= maxStageErrors {
				return err
			}
		case !found:
			return fmt.Errorf("the TestRun %s was deleted before it finished", t.name)
		default:
			stageErrors = 0
			stage = s
		}

		switch stage {
		case stageError:
			return fmt.Errorf("the TestRun %s ended in stage error; see kubectl describe testrun %s --namespace %s", t.name, t.name, t.namespace)
		case stageStarted, stageStopped, stageFinished:
			if !followed {
				followed = true
				a.follow(ctx, t)
				// The runners are done when their logs end, so the stage is
				// asked for again at once.
				continue
			}
			if stage == stageFinished {
				return nil
			}
		}

		select {
		case <-ctx.Done():
			return a.timedOut(ctx, ctx.Err(), stage)
		case <-time.After(interval):
		}
	}
}

// stage is the stage of the TestRun, and whether it exists. A TestRun the k6
// operator has not got to yet has no stage.
func (a Applier) stage(ctx context.Context, t distTest) (stage string, found bool, err error) {
	var out bytes.Buffer
	err = a.Kubectl(ctx, &out, "get", "testrun", t.name, "--namespace", t.namespace, "--ignore-not-found",
		"--output", "jsonpath={.metadata.name} {.status.stage}")
	if err != nil {
		return "", false, err
	}
	s := strings.TrimSpace(out.String())
	if s == "" {
		return "", false, nil
	}
	_, stage, _ = strings.Cut(s, " ")
	return stage, true, nil
}

// follow prints the logs of the runner pods of the test until they end. A
// failure is printed, and the wait goes on.
func (a Applier) follow(ctx context.Context, t distTest) {
	args := []string{"logs", "--follow", "--tail=-1", "--namespace", t.namespace,
		"--selector", "uniq_name=" + t.uniqName + ",runner=true"}
	if t.parallelism > 1 {
		// kubectl follows at most five pods unless told otherwise.
		args = append(args, "--prefix", "--max-log-requests="+strconv.Itoa(max(t.parallelism, 5)))
	}
	if err := a.Kubectl(ctx, a.Out, args...); err != nil && ctx.Err() == nil {
		fmt.Fprintf(a.Out, "%s: could not follow the logs: %v\n", t.id, err)
	}
}

// timedOut is err, or, when ctx ran out of time, an error that says the test
// did not finish within the timeout.
func (a Applier) timedOut(ctx context.Context, err error, stage string) error {
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return err
	}
	if stage == "" {
		stage = "none"
	}
	return fmt.Errorf("the TestRun did not finish within %s (last stage: %s); it is left running", a.Timeout, stage)
}
