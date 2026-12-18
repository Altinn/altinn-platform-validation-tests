package k6runall

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestK6SummaryJS runs k6, which must be on PATH, on a run-all.js that
// exports the handleSummary in K6/summary.js, and reads what it prints, as
// testudo reads the logs of the runner. K6/summary.js imports the k6-summary
// jslib, which k6 fetches from jslib.k6.io.
func TestK6SummaryJS(t *testing.T) {
	var out strings.Builder
	w := newSummaryWriter(&out)
	cmd := exec.Command("k6", "run", "--quiet", "testdata/summary/run-all.js")
	cmd.Env = append(os.Environ(), "K6_NO_USAGE_REPORT=true")
	cmd.Stdout = w
	var exitErr *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exitErr) {
		t.Fatalf("expected k6 to fail on the threshold, got %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := w.Summary()
	if err != nil || s == nil {
		t.Fatalf("expected a summary, got %v, %v\n%s", s, err, out.String())
	}
	res := Result{Folder: "testdata/summary", Summary: s}
	want := []string{
		"check failed 1 of 1 times: A group > the second check fails",
		"threshold crossed: checks rate==1",
	}
	if got := res.Problems(); !slices.Equal(got, want) {
		t.Errorf("expected the problems\n%q\nactual\n%q", want, got)
	}
	if s.ChecksPassed() != 1 || s.Metrics["iterations"]["count"] != 1 {
		t.Errorf("unexpected summary %+v", s)
	}
	// The k6 summary is printed, without the line testudo reads.
	if !strings.Contains(out.String(), "✓ the first check passes") || strings.Contains(out.String(), summaryMarker) {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}

func TestSummaryWriter(t *testing.T) {
	var out strings.Builder
	w := newSummaryWriter(&out)
	// Written in pieces, as from a pipe, with a prefix, as kubectl logs
	// --prefix writes it.
	for _, p := range []string{
		"running (0", "0m01.0s)\n",
		"[pod/x/k6] " + summaryMarker + `{"duration_ms":1500,"checks":[{"groups":["G"],"name":"c","passes":2,"fails":1}],`,
		`"thresholds":[{"metric":"checks","threshold":"rate==1","ok":false}],"metrics":{"http_reqs":{"count":4,"rate":2},"http_req_failed":{"passes":1,"fails":3,"rate":0.25}}}` + "\n",
		"done",
	} {
		if _, err := w.Write([]byte(p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if want := "running (00m01.0s)\ndone"; out.String() != want {
		t.Errorf("expected the output %q, got %q", want, out.String())
	}
	s, err := w.Summary()
	if err != nil || s == nil {
		t.Fatalf("expected a summary, got %v, %v", s, err)
	}
	if s.ChecksPassed() != 2 || s.ChecksFailed() != 1 || s.Requests() != 4 || s.FailedRequests() != 1 || s.Duration().Milliseconds() != 1500 {
		t.Errorf("unexpected summary %+v", s)
	}
	if got := checkName(s.Checks[0]); got != "G > c" {
		t.Errorf("expected the check name G > c, got %q", got)
	}
}

func TestSummaryWriterBrokenSummary(t *testing.T) {
	w := newSummaryWriter(nil)
	if _, err := w.Write([]byte(summaryMarker + "{not json\n")); err != nil {
		t.Fatal(err)
	}
	if s, err := w.Summary(); s != nil || err == nil {
		t.Errorf("expected an error, got %v, %v", s, err)
	}
	// A later summary that can be read wins.
	if _, err := w.Write([]byte(summaryMarker + "{}\n")); err != nil {
		t.Fatal(err)
	}
	if s, err := w.Summary(); s == nil || err != nil {
		t.Errorf("expected a summary, got %v, %v", s, err)
	}
}
