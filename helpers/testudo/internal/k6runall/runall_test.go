package k6runall

import (
	"context"
	"encoding/json"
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

// These tests run k6, which must be on PATH, on the run-all.js files in
// testdata/. They send no requests.
func TestRunLocally(t *testing.T) {
	t.Setenv("ENVIRONMENT", "at23")
	var out, errOut strings.Builder
	r := Runner{
		Folders:       []string{"testdata/passing", "testdata/failing/run-all.js", "testdata/setup-error"},
		K6Args:        []string{"--quiet"},
		WorkDirectory: filepath.Join(t.TempDir(), ".run-all"),
		Out:           &out,
		ErrOut:        &errOut,
	}
	report, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if report.Environment != "at23" || report.InKubernetes || len(report.Results) != 3 || report.Failed() != 2 {
		t.Fatalf("unexpected report %+v", report)
	}
	if strings.Contains(out.String(), summaryMarker) {
		t.Errorf("expected the summary line to be left out of the output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "testudo: [2/3] testdata/failing/run-all.js") {
		t.Errorf("expected the progress in the output:\n%s", out.String())
	}

	passing := report.Results[0]
	if !passing.Passed() || passing.Folder != "testdata/passing" || passing.ExitCode != 0 {
		t.Errorf("expected testdata/passing to pass: %+v, %q", passing, passing.Problems())
	}
	if s := passing.Summary; s == nil || s.ChecksPassed() != 2 || s.ChecksFailed() != 0 || s.Iterations() != 1 || s.Errors() != 0 || len(s.Thresholds) != 1 {
		t.Errorf("unexpected summary %+v", passing.Summary)
	}

	failing := report.Results[1]
	if failing.Folder != "testdata/failing" || failing.Summary == nil || failing.Summary.IterationErrors() != 1 {
		t.Errorf("unexpected result %+v", failing)
	}
	wantProblems := []string{
		"an error stopped 1 iteration, so the tests after it did not run; see the log above",
		"check failed 1 of 1 times: A group > the second check fails",
		"threshold crossed: checks rate==1",
		"k6 exited with code 99",
	}
	if got := failing.Problems(); !slices.Equal(got, wantProblems) {
		t.Errorf("expected the problems\n%q\nactual\n%q", wantProblems, got)
	}
	if !strings.Contains(errOut.String(), "the third test failed") || !strings.Contains(errOut.String(), "teardown ran") {
		t.Errorf("expected the k6 log on stderr:\n%s", errOut.String())
	}

	setupError := report.Results[2]
	if setupError.Summary == nil || setupError.Summary.SetupErrors() != 1 || setupError.ExitCode == 0 ||
		!slices.Contains(setupError.Problems(), "an error stopped setup, so no test ran; see the log above") {
		t.Errorf("unexpected result %+v, %q", setupError, setupError.Problems())
	}
}

func TestRunChecksTheFoldersFirst(t *testing.T) {
	work := filepath.Join(t.TempDir(), ".run-all")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		folders []string
		want    error
	}{
		{nil, errs.Invalid},
		{[]string{"testdata/passing", "testdata/missing"}, errs.NotFound},
		{[]string{"testdata"}, errs.NotFound},
		{[]string{"testdata/passing", "testdata/passing/run-all.js"}, errs.Invalid},
	} {
		r := Runner{Folders: tt.folders, WorkDirectory: work}
		if _, err := r.Run(context.Background()); !errors.Is(err, tt.want) {
			t.Errorf("%q: expected %v, got %v", tt.folders, tt.want, err)
		}
	}
	// Nothing ran, so the work folder was not emptied.
	if _, err := os.Stat(work); err != nil {
		t.Errorf("expected %s to be left: %v", work, err)
	}
}

// fakeKubectl answers the kubectl commands of a run in the k6 cluster.
type fakeKubectl struct {
	calls [][]string
	// stage is what kubectl get says, finished by default.
	stage string
	// follow and logs are the logs kubectl logs prints with and without
	// --follow.
	follow, logs string
}

func (f *fakeKubectl) run(ctx context.Context, out io.Writer, args ...string) error {
	f.calls = append(f.calls, args)
	switch args[0] {
	case "apply":
		fmt.Fprintf(out, "applied %s\n", filepath.Base(args[3]))
	case "get":
		stage := f.stage
		if stage == "" {
			stage = "finished"
		}
		fmt.Fprintf(out, "%s %s", args[2], stage)
	case "logs":
		if slices.Contains(args, "--follow") {
			fmt.Fprint(out, f.follow)
		} else {
			fmt.Fprint(out, f.logs)
		}
	}
	return nil
}

func (f *fakeKubectl) commands() []string {
	var s []string
	for _, c := range f.calls {
		if c[0] == "logs" && slices.Contains(c, "--follow") {
			s = append(s, "logs --follow")
		} else {
			s = append(s, c[0])
		}
	}
	return s
}

func summaryLine(t *testing.T, s Summary) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return "\n" + summaryMarker + string(b) + "\n"
}

func clusterRunner(t *testing.T, k *fakeKubectl) Runner {
	return Runner{
		Folders:       []string{"testdata/cluster"},
		K6Args:        []string{"--quiet"},
		WorkDirectory: filepath.Join(t.TempDir(), ".run-all"),
		Kubernetes: &Kubernetes{
			Environment:  "at23",
			Secrets:      []string{"extra-secret", "area-secret-at23"},
			Kubectl:      k.run,
			PollInterval: time.Millisecond,
		},
		Now: func() time.Time { return time.UnixMilli(1700000000000) },
	}
}

// k6 makes the archive, so it must be on PATH.
func TestRunInKubernetes(t *testing.T) {
	passed := Summary{DurationMs: 2000, Checks: []Check{{Name: "ok", Passes: 3}}, Metrics: map[string]map[string]float64{"http_reqs": {"count": 3}}}
	k := &fakeKubectl{follow: "k6 is running\n" + summaryLine(t, passed)}
	var out strings.Builder
	r := clusterRunner(t, k)
	r.Out = &out
	report, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !report.InKubernetes || report.Environment != "at23" || len(report.Results) != 1 {
		t.Fatalf("unexpected report %+v", report)
	}
	res := report.Results[0]
	if !res.Passed() || res.Namespace != "cluster-area" || !strings.HasPrefix(res.TestRun, "at23-1700000000000-") {
		t.Errorf("unexpected result %+v, %q", res, res.Problems())
	}
	if res.Summary == nil || res.Summary.ChecksPassed() != 3 || res.Summary.Requests() != 3 {
		t.Errorf("unexpected summary %+v", res.Summary)
	}
	if want := []string{"apply", "get", "logs --follow", "get"}; !slices.Equal(k.commands(), want) {
		t.Errorf("expected the kubectl commands %q, got %q", want, k.commands())
	}
	for _, want := range []string{
		"testudo: [1/1] testdata/cluster/run-all.js in at23, namespace cluster-area",
		"testudo: applying TestRun " + res.TestRun + " in namespace cluster-area",
		"applied 1-testdata-cluster",
		"k6 is running",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("expected %q in the output:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), summaryMarker) {
		t.Errorf("expected the summary line to be left out of the output:\n%s", out.String())
	}

	// The secrets of both config files for at23, and those given.
	b, err := os.ReadFile(filepath.Join(r.WorkDirectory, "1-testdata-cluster", "testrun.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tr struct {
		Metadata struct {
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec struct {
			Arguments string `json:"arguments"`
			Runner    struct {
				EnvFrom []struct {
					SecretRef *struct {
						Name string `json:"name"`
					} `json:"secretRef"`
				} `json:"envFrom"`
			} `json:"runner"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	var secrets []string
	for _, e := range tr.Spec.Runner.EnvFrom {
		if e.SecretRef != nil {
			secrets = append(secrets, e.SecretRef.Name)
		}
	}
	if want := []string{"token-generator-creds", "area-secret-at23", "sub-secret-at23", "extra-secret"}; !slices.Equal(secrets, want) {
		t.Errorf("expected the secrets %q, got %q", want, secrets)
	}
	for key, want := range map[string]string{
		"k6-action-image/testid":       "at23-run-all-testdata-cluster",
		"k6-action-image/test_scope":   "cluster",
		"k6-action-image/testfilename": "testdata/cluster/run-all.js",
	} {
		if got := tr.Metadata.Annotations[key]; got != want {
			t.Errorf("expected %s=%s, got %q", key, want, got)
		}
	}
	if !strings.HasSuffix(tr.Spec.Arguments, "--tag test_scope=cluster --quiet") {
		t.Errorf("unexpected arguments %q", tr.Spec.Arguments)
	}
}

// When following the logs did not get the summary, they are read once more.
func TestRunInKubernetesReadsTheLogsAgain(t *testing.T) {
	failed := Summary{Checks: []Check{{Name: "bad", Fails: 1}}}
	k := &fakeKubectl{stage: "error", logs: summaryLine(t, failed)}
	report, err := clusterRunner(t, k).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"apply", "get", "logs"}; !slices.Equal(k.commands(), want) {
		t.Errorf("expected the kubectl commands %q, got %q", want, k.commands())
	}
	res := report.Results[0]
	problems := res.Problems()
	if res.Passed() || res.Summary == nil || len(problems) != 2 ||
		!strings.Contains(problems[0], "ended in stage error") || problems[1] != "check failed 1 of 1 times: bad" {
		t.Errorf("unexpected result %+v, %q", res, problems)
	}
	if report.Failed() != 1 {
		t.Errorf("expected one failed run-all.js, got %d", report.Failed())
	}
}

func TestKubernetesNamespace(t *testing.T) {
	other := t.TempDir()
	for name, namespace := range map[string]string{"functional.yaml": "one", "sub/smoke.yaml": "two"} {
		path := filepath.Join(other, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("namespace: "+namespace+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name, folder, namespace, environment, want string
		err                                        error
	}{
		{"from the config files", "testdata/cluster", "", "at23", "cluster-area", nil},
		{"given", "testdata/cluster", "given", "at23", "given", nil},
		{"no config files", "testdata/passing", "", "at23", "", errs.Invalid},
		{"no config files, given", "testdata/passing", "given", "at23", "given", nil},
		{"two namespaces", other, "", "at23", "", errs.Invalid},
		{"two namespaces, given", other, "given", "at23", "given", nil},
		{"unknown environment", "testdata/cluster", "", "at21", "", errs.Invalid},
	} {
		k := &Kubernetes{Environment: tt.environment, Namespace: tt.namespace}
		folders := []folder{{path: tt.folder, display: tt.folder}}
		err := k.settings(folders)
		if !errors.Is(err, tt.err) || (tt.err == nil && err != nil) {
			t.Errorf("%s: expected %v, got %v", tt.name, tt.err, err)
			continue
		}
		if err == nil && folders[0].namespace != tt.want {
			t.Errorf("%s: expected the namespace %q, got %q", tt.name, tt.want, folders[0].namespace)
		}
	}
}

func TestSanitize(t *testing.T) {
	for s, want := range map[string]string{
		"K6/api/tests/portaler": "k6-api-tests-portaler",
		"../tests/Some_Folder/": "tests-some-folder",
		// The end is kept, since it tells the folders apart.
		"K6/api/tests/access-management/resource-owner/get-authorized-parties/for-user-many-parties": "authorized-parties-for-user-many-parties",
		"/": "run-all",
	} {
		if got := sanitize(s); got != want {
			t.Errorf("%s: expected %s, got %s", s, want, got)
		}
	}
}
