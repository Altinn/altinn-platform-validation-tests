package k6manifest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// distFixture is a test in a .dist/ folder.
type distFixture struct {
	id          string
	run         string // the run annotation, if any
	order       string // the order annotation, if any
	parallelism int
}

// testRunName is the name of the fixture's TestRun, and its uniq_name.
func (f distFixture) testRunName() string { return "tr-" + f.id }

// writeDist writes a testrun.json and a configmap.json for each test to a new
// folder and returns it.
func writeDist(t *testing.T, tests ...distFixture) string {
	t.Helper()
	dist := t.TempDir()
	for _, f := range tests {
		annotations := map[string]string{"k6-action-image/testid": f.id}
		if f.run != "" {
			annotations[runAnnotation] = f.run
		}
		if f.order != "" {
			annotations[orderAnnotation] = f.order
		}
		b, err := manifestJSON(map[string]any{
			"apiVersion": "k6.io/v1alpha1",
			"kind":       "TestRun",
			"metadata": map[string]any{
				"name":        f.testRunName(),
				"namespace":   "platform",
				"labels":      map[string]string{"uniq_name": f.testRunName()},
				"annotations": annotations,
			},
			"spec": map[string]any{"parallelism": max(f.parallelism, 1)},
		})
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(dist, f.id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, content := range map[string][]byte{"testrun.json": b, "configmap.json": []byte("{}")} {
			if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dist
}

// fakeKubectl answers the kubectl commands apply runs, and records them.
type fakeKubectl struct {
	calls [][]string
	// stages are what kubectl get says for each TestRun, one for each call;
	// the last is said again after that, and a TestRun without stages is
	// finished. "gone" is a TestRun that does not exist, and "fail" a
	// kubectl get that fails.
	stages map[string][]string
	// failApply are the test folders that cannot be applied.
	failApply map[string]bool
	// onGet is called for each kubectl get.
	onGet func()
}

func (f *fakeKubectl) run(ctx context.Context, out io.Writer, args ...string) error {
	f.calls = append(f.calls, args)
	if err := ctx.Err(); err != nil {
		return err
	}
	switch args[0] {
	case "apply":
		if f.failApply[filepath.Base(args[3])] {
			return errors.New("apply failed")
		}
		fmt.Fprintf(out, "applied %s\n", args[3])
	case "get":
		if f.onGet != nil {
			f.onGet()
		}
		name := args[2]
		stage := stageFinished
		if stages := f.stages[name]; len(stages) > 0 {
			stage = stages[0]
			if len(stages) > 1 {
				f.stages[name] = stages[1:]
			}
		}
		switch stage {
		case "fail":
			return errors.New("connection refused")
		case "gone":
		default:
			fmt.Fprintf(out, "%s %s", name, stage)
		}
	case "logs":
		fmt.Fprintf(out, "logs of %s\n", args[slices.Index(args, "--selector")+1])
	}
	return nil
}

// summary is each call as the command and the test or TestRun it is for,
// e.g. "apply b" and "get tr-b".
func (f *fakeKubectl) summary() []string {
	var s []string
	for _, c := range f.calls {
		switch c[0] {
		case "apply":
			s = append(s, "apply "+filepath.Base(c[3]))
		case "get":
			s = append(s, "get "+c[2])
		case "logs":
			s = append(s, "logs "+c[slices.Index(c, "--selector")+1])
		}
	}
	return s
}

func newApplier(dist string, k *fakeKubectl) Applier {
	return Applier{DistDirectory: dist, Kubectl: k.run, PollInterval: time.Millisecond}
}

func TestApplyAllAtOnceByDefault(t *testing.T) {
	dist := writeDist(t, distFixture{id: "a"}, distFixture{id: "b", run: "parallel"})
	k := &fakeKubectl{}
	if err := newApplier(dist, k).Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"apply", "--server-side", "-f", dist, "-R"}}
	if !slices.EqualFunc(k.calls, want, slices.Equal) {
		t.Errorf("expected %q, actual %q", want, k.calls)
	}
}

// The tests are applied in the order of the config file, each when the one
// before it has finished.
func TestApplyOneAtATimeInOrder(t *testing.T) {
	dist := writeDist(t,
		distFixture{id: "a", run: "sequential", order: "3"},
		distFixture{id: "b", run: "sequential", order: "1"},
		distFixture{id: "c", run: "sequential", order: "2"},
	)
	k := &fakeKubectl{stages: map[string][]string{
		"tr-b": {"", "initialization", "started", "finished"},
		"tr-c": {"started", "stopped", "finished"},
	}}
	var out strings.Builder
	a := newApplier(dist, k)
	a.Out = &out
	if err := a.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"apply b", "get tr-b", "get tr-b", "get tr-b", "get tr-b",
		"apply c", "get tr-c", "get tr-c", "get tr-c",
		"apply a", "get tr-a",
	}
	if got := k.summary(); !slices.Equal(got, want) {
		t.Errorf("expected\n%q\nactual\n%q", want, got)
	}
	for _, line := range []string{"[1/3] b: applying TestRun tr-b in platform", "[2/3] c: finished", "[3/3] a: finished"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("expected %q in\n%s", line, out.String())
		}
	}
}

// --sequential applies tests without the annotations one at a time too, by
// test id, and only one test in the folder needs to say sequential.
func TestApplySequentialWithoutAnnotations(t *testing.T) {
	for _, tt := range []struct {
		name       string
		sequential bool
		tests      []distFixture
		want       []string
	}{
		{"--sequential", true, []distFixture{{id: "b"}, {id: "a"}}, []string{"apply a", "get tr-a", "apply b", "get tr-b"}},
		{"one test says sequential", false,
			[]distFixture{{id: "a"}, {id: "b", run: "sequential", order: "1"}},
			[]string{"apply b", "get tr-b", "apply a", "get tr-a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := &fakeKubectl{}
			a := newApplier(writeDist(t, tt.tests...), k)
			a.Sequential = tt.sequential
			if err := a.Apply(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := k.summary(); !slices.Equal(got, tt.want) {
				t.Errorf("expected %q, actual %q", tt.want, got)
			}
		})
	}
}

// A test that fails does not stop the others, and every failed test is in
// the error, with its test id.
func TestApplyGoesOnAfterFailedTests(t *testing.T) {
	dist := writeDist(t,
		distFixture{id: "ended-in-error", run: "sequential", order: "1"},
		distFixture{id: "too-slow", run: "sequential", order: "2"},
		distFixture{id: "not-applied", run: "sequential", order: "3"},
		distFixture{id: "deleted", run: "sequential", order: "4"},
		distFixture{id: "made-it", run: "sequential", order: "5"},
	)
	k := &fakeKubectl{
		stages: map[string][]string{
			"tr-ended-in-error": {"started", "error"},
			"tr-too-slow":       {"started"},
			"tr-deleted":        {"started", "gone"},
		},
		failApply: map[string]bool{"not-applied": true},
	}
	a := newApplier(dist, k)
	a.Timeout = 50 * time.Millisecond

	err := a.Apply(context.Background())

	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{
		"ended-in-error: the TestRun tr-ended-in-error ended in stage error",
		"too-slow: the TestRun did not finish within 50ms (last stage: started)",
		"not-applied: apply failed",
		"deleted: the TestRun tr-deleted was deleted before it finished",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected %q in\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "made-it") {
		t.Errorf("the test that finished is among the errors:\n%v", err)
	}
	if got := k.summary(); !slices.Contains(got, "apply made-it") {
		t.Errorf("the tests after the failed ones were not applied: %q", got)
	}
}

func TestApplyFollowsTheLogs(t *testing.T) {
	for _, tt := range []struct {
		name   string
		test   distFixture
		stages []string
		args   []string
	}{
		{"one runner", distFixture{id: "a", run: "sequential", order: "1"},
			[]string{"initialization", "started", "finished"}, nil},
		{"eight runners", distFixture{id: "a", run: "sequential", order: "1", parallelism: 8},
			[]string{"started", "finished"}, []string{"--prefix", "--max-log-requests=8"}},
		// A test that is done before apply sees it start still gets its
		// logs.
		{"already finished", distFixture{id: "a", run: "sequential", order: "1"},
			[]string{"finished"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := &fakeKubectl{stages: map[string][]string{"tr-a": tt.stages}}
			var out strings.Builder
			a := newApplier(writeDist(t, tt.test), k)
			a.Follow, a.Out = true, &out
			if err := a.Apply(context.Background()); err != nil {
				t.Fatal(err)
			}
			var logs [][]string
			for _, c := range k.calls {
				if c[0] == "logs" {
					logs = append(logs, c)
				}
			}
			want := append([]string{"logs", "--follow", "--tail=-1", "--namespace", "platform",
				"--selector", "uniq_name=tr-a,runner=true"}, tt.args...)
			if len(logs) != 1 || !slices.Equal(logs[0], want) {
				t.Errorf("expected one %q, actual %q", want, logs)
			}
			if !strings.Contains(out.String(), "logs of uniq_name=tr-a,runner=true") {
				t.Errorf("the logs were not printed:\n%s", out.String())
			}
		})
	}
}

func TestApplyFollowNeedsOneAtATime(t *testing.T) {
	k := &fakeKubectl{}
	a := newApplier(writeDist(t, distFixture{id: "a"}), k)
	a.Follow = true
	if err := a.Apply(context.Background()); !errors.Is(err, errs.Invalid) {
		t.Errorf("expected errs.Invalid, got %v", err)
	}
	if len(k.calls) > 0 {
		t.Errorf("kubectl was run: %q", k.calls)
	}
}

// Asking for the stage may fail now and then, but not three times in a row.
func TestApplyStageErrors(t *testing.T) {
	for _, tt := range []struct {
		stages []string
		ok     bool
	}{
		{[]string{"fail", "started", "fail", "fail", "finished"}, true},
		{[]string{"started", "fail", "fail", "fail"}, false},
	} {
		k := &fakeKubectl{stages: map[string][]string{"tr-a": tt.stages}}
		err := newApplier(writeDist(t, distFixture{id: "a", run: "sequential", order: "1"}), k).Apply(context.Background())
		if tt.ok && err != nil {
			t.Errorf("%q: %v", tt.stages, err)
		}
		if !tt.ok && (err == nil || !strings.Contains(err.Error(), "connection refused")) {
			t.Errorf("%q: expected the kubectl error, got %v", tt.stages, err)
		}
	}
}

// When apply is stopped, the tests after the one it waits for are not
// applied.
func TestApplyStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	k := &fakeKubectl{stages: map[string][]string{"tr-a": {"started"}}, onGet: cancel}
	dist := writeDist(t,
		distFixture{id: "a", run: "sequential", order: "1"},
		distFixture{id: "b", run: "sequential", order: "2"},
	)

	err := newApplier(dist, k).Apply(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
	if got := k.summary(); slices.Contains(got, "apply b") {
		t.Errorf("b was applied after apply was stopped: %q", got)
	}
}

func TestApplyNeedsTests(t *testing.T) {
	k := &fakeKubectl{}
	for name, dist := range map[string]string{
		"missing folder": filepath.Join(t.TempDir(), ".dist"),
		"empty folder":   t.TempDir(),
	} {
		if err := newApplier(dist, k).Apply(context.Background()); !errors.Is(err, errs.NotFound) {
			t.Errorf("%s: expected errs.NotFound, got %v", name, err)
		}
	}
	if len(k.calls) > 0 {
		t.Errorf("kubectl was run: %q", k.calls)
	}
}

func TestApplyRejectsABadOrder(t *testing.T) {
	for _, order := range []string{"first", "0", "-1"} {
		k := &fakeKubectl{}
		dist := writeDist(t, distFixture{id: "a", run: "sequential", order: order})
		if err := newApplier(dist, k).Apply(context.Background()); !errors.Is(err, errs.Invalid) {
			t.Errorf("order %q: expected errs.Invalid, got %v", order, err)
		}
		if len(k.calls) > 0 {
			t.Errorf("order %q: kubectl was run: %q", order, k.calls)
		}
	}
}

// Only the TestRun of a test in a run: sequential file gets the annotations,
// and not its runner pods, so the other TestRuns are as before.
func TestSequentialTestRunAnnotations(t *testing.T) {
	cluster, err := loadK6Cluster()
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []RunMode{"", RunParallel, RunSequential} {
		tr, err := newTestRun(testRunParameters{
			uniqName: "at22-1700000000000-abcde", namespace: "platform", environment: "at22",
			nodeType: "default", run: run, order: 3,
		}, cluster)
		if err != nil {
			t.Fatal(err)
		}
		gotRun, hasRun := tr.Metadata.Annotations[runAnnotation]
		gotOrder, hasOrder := tr.Metadata.Annotations[orderAnnotation]
		if run == RunSequential {
			if gotRun != "sequential" || gotOrder != "3" {
				t.Errorf("run: sequential: expected the annotations sequential and 3, actual %q and %q", gotRun, gotOrder)
			}
		} else if hasRun || hasOrder {
			t.Errorf("run: %q: expected no annotations, actual %q and %q", run, gotRun, gotOrder)
		}
		for _, key := range []string{runAnnotation, orderAnnotation} {
			if _, ok := tr.Spec.Runner.Metadata.Annotations[key]; ok {
				t.Errorf("run: %q: the runner pods got %s", run, key)
			}
		}
	}
}

// The order is the place of the test among the enabled tests in the config
// file, so a disabled test leaves no gap.
func TestGenerateWritesTheOrder(t *testing.T) {
	requireTools(t, "k6")
	g := initGenerator(t.TempDir(), t.TempDir(), t.TempDir())
	cf, err := g.Initialize(writeConfig(t, `namespace: platform
run: sequential
test_definitions:
  - test_file: test_service/k8s_wrapper/get_deployments.js
    contexts:
      - environment: at23
        test_run:
          id: first
      - environment: at22
        test_type:
          type: functional
          enabled: false
        test_run:
          id: disabled
      - environment: yt01
        test_run:
          id: second
  - test_file: test_service/k8s_wrapper/get_deployments.js
    contexts:
      - environment: tt02
        test_run:
          id: third
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Generate(*cf); err != nil {
		t.Fatal(err)
	}

	tests, err := Applier{DistDirectory: g.DistDirectory}.readTests()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tt := range tests {
		if !tt.sequential {
			t.Errorf("%s is not sequential", tt.id)
		}
		got = append(got, fmt.Sprintf("%d %s", tt.order, tt.id))
	}
	if want := []string{"1 first", "2 second", "3 third"}; !slices.Equal(got, want) {
		t.Errorf("expected %q, actual %q", want, got)
	}
}
