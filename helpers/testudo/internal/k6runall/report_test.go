package k6runall

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWriteReport(t *testing.T) {
	report := Report{
		Environment:  "at23",
		InKubernetes: true,
		Duration:     83 * time.Second,
		Results: []Result{
			{
				Folder: "K6/api/tests/portaler",
				Summary: &Summary{
					DurationMs: 12345,
					Checks:     []Check{{Name: "a", Passes: 40}, {Groups: []string{"G"}, Name: "b", Passes: 5}},
					Metrics:    map[string]map[string]float64{"http_reqs": {"count": 30}, "http_req_failed": {"passes": 2, "fails": 28}},
				},
			},
			{
				Folder:    "K6/api/tests/access-management/enduser/activity-log",
				Namespace: "access-management",
				TestRun:   "at23-1700000000000-abcde",
				Summary: &Summary{
					DurationMs: 51700,
					Checks:     []Check{{Name: "a", Passes: 80}, {Groups: []string{"G", "H"}, Name: "Status is 200", Passes: 3, Fails: 3}},
					Thresholds: []Threshold{{Metric: "checks", Threshold: "rate>0.99", OK: false}, {Metric: "http_req_duration", Threshold: "p(95)<500", OK: true}},
					Metrics:    map[string]map[string]float64{"http_reqs": {"count": 58}, "http_req_failed": {"passes": 2}, "testudo_iteration_errors": {"count": 1}},
				},
			},
			{
				Folder:   "K6/api/tests/register",
				Err:      errors.New("the TestRun did not finish within 30m0s (last stage: started); it is left running"),
				Duration: 30 * time.Minute,
			},
		},
	}
	var out strings.Builder
	if err := WriteReport(&out, report); err != nil {
		t.Fatal(err)
	}
	want := `
testudo k6 run-all summary
  environment:    at23
  ran:            in the k6 cluster
  duration:       1m23s
  run-all.js:     3 ran, 1 passed, 2 failed
  checks:         131 ran, 128 passed, 3 failed
  HTTP requests:  88 sent, 4 failed
  errors:         1

RESULT  CHECKS  FAILED  REQUESTS  FAILED  ERRORS  DURATION  FOLDER
passed  45      0       30        2       0       12.3s     K6/api/tests/portaler
FAILED  86      3       58        2       1       51.7s     K6/api/tests/access-management/enduser/activity-log
FAILED  -       -       -         -       -       30m0s     K6/api/tests/register

FAILED: K6/api/tests/access-management/enduser/activity-log (TestRun at23-1700000000000-abcde, namespace access-management)
  - an error stopped 1 iteration, so the tests after it did not run; see the log above
  - check failed 3 of 6 times: G > H > Status is 200
  - threshold crossed: checks rate>0.99

FAILED: K6/api/tests/register
  - the TestRun did not finish within 30m0s (last stage: started); it is left running
  - k6 printed no summary; see its output above
`
	if out.String() != want {
		t.Errorf("expected\n%s\nactual\n%s", want, out.String())
	}
}

func TestWriteReportOnThisMachine(t *testing.T) {
	var out strings.Builder
	if err := WriteReport(&out, Report{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"environment:    unknown (ENVIRONMENT is not set)", "ran:            on this machine", "run-all.js:     0 ran, 0 passed, 0 failed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("expected %q in\n%s", want, out.String())
		}
	}
}
