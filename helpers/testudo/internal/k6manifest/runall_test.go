package k6manifest

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// ApplyTest applies the one folder it is given, waits until the TestRun has
// finished, and follows its logs.
func TestApplyTest(t *testing.T) {
	dist := writeDist(t, distFixture{id: "a"}, distFixture{id: "b"})
	k := &fakeKubectl{stages: map[string][]string{"tr-b": {"", "started", "finished"}}}
	var out strings.Builder
	a := Applier{Kubectl: k.run, Out: &out, Follow: true, PollInterval: time.Millisecond}
	if err := a.ApplyTest(context.Background(), filepath.Join(dist, "b")); err != nil {
		t.Fatal(err)
	}
	want := []string{"apply b", "get tr-b", "get tr-b", "logs uniq_name=tr-b,runner=true", "get tr-b"}
	if got := k.summary(); !slices.Equal(got, want) {
		t.Errorf("expected\n%q\nactual\n%q", want, got)
	}
	if got := k.calls[0][3]; got != filepath.Join(dist, "b") {
		t.Errorf("expected %s to be applied, got %s", filepath.Join(dist, "b"), got)
	}
	if !strings.Contains(out.String(), "logs of uniq_name=tr-b,runner=true") {
		t.Errorf("expected the logs in the output, got\n%s", out.String())
	}
}

func TestApplyTestFails(t *testing.T) {
	dist := writeDist(t, distFixture{id: "a"})
	k := &fakeKubectl{stages: map[string][]string{"tr-a": {"error"}}}
	a := Applier{Kubectl: k.run, PollInterval: time.Millisecond}
	err := a.ApplyTest(context.Background(), filepath.Join(dist, "a"))
	if err == nil || !strings.Contains(err.Error(), "ended in stage error") {
		t.Errorf("expected the TestRun to fail, got %v", err)
	}
	if err := a.ApplyTest(context.Background(), filepath.Join(dist, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected a missing folder to fail, got %v", err)
	}
}

// WriteRunAll makes a TestRun like the one of a functional test, but without
// Prometheus and with optional secrets.
func TestWriteRunAll(t *testing.T) {
	work := t.TempDir()
	script := filepath.Join(work, "entry.js")
	if err := os.WriteFile(script, []byte("export default function () {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(work, "1-portaler")
	generationTime := time.UnixMilli(1700000000000)
	name, err := WriteRunAll(RunAllTest{
		ID:             "at23-run-all-portaler",
		Scope:          "portaler",
		Script:         script,
		TestFile:       "K6/api/tests/portaler/run-all.js",
		Environment:    "at23",
		Namespace:      "portaler",
		Secrets:        []string{"secret-b", "token-generator-creds", "secret-a"},
		K6Args:         "--quiet -e FOO=bar",
		GenerationTime: generationTime,
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := testRunName("at23", "at23-run-all-portaler", 1700000000000); name != want {
		t.Errorf("expected the TestRun name %s, got %s", want, name)
	}
	for _, file := range []string{"archive.tar", "configmap.json", "testrun.json"} {
		if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
			t.Errorf("expected %s: %v", file, err)
		}
	}

	var tr testRun
	b, err := os.ReadFile(filepath.Join(dir, "testrun.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	if tr.Metadata.Name != name || tr.Metadata.Namespace != "portaler" || tr.Metadata.Labels["generated-by"] != generatedBy {
		t.Errorf("unexpected metadata: %+v", tr.Metadata)
	}
	if _, ok := tr.Metadata.Annotations[runAnnotation]; ok {
		t.Errorf("expected no %s annotation: %v", runAnnotation, tr.Metadata.Annotations)
	}
	wantArgs := "--tag testid=at23-run-all-portaler --tag namespace=portaler --tag deploy_env=at23 --tag test_name=run-all --tag test_scope=portaler --quiet -e FOO=bar"
	if tr.Spec.Arguments != wantArgs {
		t.Errorf("expected the arguments\n%s\nactual\n%s", wantArgs, tr.Spec.Arguments)
	}
	if tr.Spec.Parallelism != 1 || tr.Spec.Script.ConfigMap.Name != "run-all-"+name {
		t.Errorf("unexpected spec: %+v", tr.Spec)
	}
	env := map[string]string{}
	for _, e := range tr.Spec.Runner.Env {
		env[e.Name] = e.Value
	}
	for name, value := range map[string]string{"ENVIRONMENT": "at23", "RUNNING_IN_K8S": "true", "TESTID": "at23-run-all-portaler", "TESTFILENAME": "K6/api/tests/portaler/run-all.js", "FOO": "bar"} {
		if env[name] != value {
			t.Errorf("expected %s=%s, got %q", name, value, env[name])
		}
	}
	for name := range env {
		if strings.HasPrefix(name, "K6_PROMETHEUS") {
			t.Errorf("expected no Prometheus settings, got %s", name)
		}
	}
	wantEnvFrom := []envFromSource{
		{ConfigMapRef: &nameRef{Name: "deploy-environments-at23"}},
		{SecretRef: &nameRef{Name: "token-generator-creds", Optional: true}},
		{SecretRef: &nameRef{Name: "secret-b", Optional: true}},
		{SecretRef: &nameRef{Name: "secret-a", Optional: true}},
	}
	b1, _ := json.Marshal(tr.Spec.Runner.EnvFrom)
	b2, _ := json.Marshal(wantEnvFrom)
	if string(b1) != string(b2) {
		t.Errorf("expected envFrom\n%s\nactual\n%s", b2, b1)
	}
	if tr.Spec.Runner.Image != runnerImage || *tr.Spec.Runner.Resources.Requests.Memory != "200Mi" {
		t.Errorf("unexpected runner: %+v", tr.Spec.Runner)
	}

	var cm struct {
		Metadata struct {
			Name   string            `json:"name"`
			Labels map[string]string `json:"labels"`
		} `json:"metadata"`
	}
	b, err = os.ReadFile(filepath.Join(dir, "configmap.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &cm); err != nil {
		t.Fatal(err)
	}
	if cm.Metadata.Name != "run-all-"+name || cm.Metadata.Labels["uniq_name"] != name || cm.Metadata.Labels["generated-by"] != generatedBy {
		t.Errorf("unexpected ConfigMap metadata: %+v", cm.Metadata)
	}

	// Apply reads it as any other test.
	dt, err := readDistTest(filepath.Join(dir, "testrun.json"))
	if err != nil || dt.uniqName != name || dt.sequential {
		t.Errorf("unexpected test %+v, %v", dt, err)
	}
}

func TestWriteRunAllChecksTheTest(t *testing.T) {
	valid := RunAllTest{ID: "x", Script: "entry.js", Environment: "at23", Namespace: "ns", GenerationTime: time.UnixMilli(1)}
	for name, change := range map[string]func(*RunAllTest){
		"no id":               func(r *RunAllTest) { r.ID = "" },
		"no script":           func(r *RunAllTest) { r.Script = "" },
		"no namespace":        func(r *RunAllTest) { r.Namespace = "" },
		"unknown environment": func(r *RunAllTest) { r.Environment = "at21" },
	} {
		test := valid
		change(&test)
		if _, err := WriteRunAll(test, t.TempDir()); !errors.Is(err, errs.Invalid) {
			t.Errorf("%s: expected errs.Invalid, got %v", name, err)
		}
	}
}

func TestReadFolderSettings(t *testing.T) {
	folder := t.TempDir()
	write := func(path, content string) {
		t.Helper()
		path = filepath.Join(folder, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("functional.yaml", `namespace: area
test_definitions:
  - test_file: a.js
    contexts:
      - environment: at23
        test_run:
          secrets: [s2, s1]
      - environment: tt02
        test_run:
          secrets: [s3]
`)
	write("sub/smoke.yaml", `namespace: area
test_definitions:
  - test_file: b.js
    contexts:
      - environment: at23
        test_type:
          enabled: false
        test_run:
          secrets: [s2, s4, token-generator-creds]
      - environment: at23
`)
	// Not a config file, so not read.
	write("sub/conf.yaml", "not: a config file\n")

	s, err := ReadFolderSettings(folder, "at23")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Namespaces, []string{"area"}) || !slices.Equal(s.Secrets, []string{"s1", "s2", "s4"}) || len(s.ConfigFiles) != 2 {
		t.Errorf("unexpected settings %+v", s)
	}

	write("other/healthcheck.yaml", "namespace: other\n")
	write("broken/browser.yaml", "namespace: x\nenviroment: at23\n")
	if _, err := ReadFolderSettings(folder, "at23"); !errors.Is(err, errs.Invalid) {
		t.Errorf("expected a broken config file to fail, got %v", err)
	}
	if err := os.RemoveAll(filepath.Join(folder, "broken")); err != nil {
		t.Fatal(err)
	}
	s, err = ReadFolderSettings(folder, "prod")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Namespaces, []string{"area", "other"}) || len(s.Secrets) != 0 {
		t.Errorf("unexpected settings %+v", s)
	}
}
