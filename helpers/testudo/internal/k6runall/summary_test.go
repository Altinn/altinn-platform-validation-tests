package k6runall

import (
	"strings"
	"testing"
)

func TestSummaryWriter(t *testing.T) {
	var out strings.Builder
	w := newSummaryWriter(&out)
	// Written in pieces, as from a pipe, with the line before the summary
	// empty, as the script prints it, and a prefix, as kubectl logs --prefix
	// writes it.
	for _, p := range []string{
		"running (0", "0m01.0s)\n",
		"\n[pod/x/k6] " + summaryMarker + `{"duration_ms":1500,"checks":[{"groups":["G"],"name":"c","passes":2,"fails":1}],`,
		`"thresholds":[{"metric":"checks","threshold":"rate==1","ok":false}],"metrics":{"http_reqs":{"count":4,"rate":2},"http_req_failed":{"passes":1,"fails":3,"rate":0.25},"testudo_iteration_errors":{"count":1}}}` + "\n",
		"\n", "done",
	} {
		if _, err := w.Write([]byte(p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if want := "running (00m01.0s)\n\ndone"; out.String() != want {
		t.Errorf("expected the output %q, got %q", want, out.String())
	}
	s, err := w.Summary()
	if err != nil || s == nil {
		t.Fatalf("expected a summary, got %v, %v", s, err)
	}
	if s.ChecksPassed() != 2 || s.ChecksFailed() != 1 || s.Requests() != 4 || s.FailedRequests() != 1 || s.Errors() != 1 || s.IterationErrors() != 1 || s.Duration().Milliseconds() != 1500 {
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
