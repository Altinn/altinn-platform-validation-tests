package k6runall

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"
)

// summaryMarker comes before the summary on the line K6/summary.js prints
// it on. It must be the same as RUN_ALL_SUMMARY_MARKER there.
const summaryMarker = "testudo-run-all-summary: "

// Summary is what the handleSummary in K6/summary.js prints when k6 is done.
type Summary struct {
	DurationMs float64     `json:"duration_ms"`
	Checks     []Check     `json:"checks"`
	Thresholds []Threshold `json:"thresholds"`
	// Metrics has the values of some of the metrics, by name, as k6 gives
	// them to handleSummary: count for a counter, and passes and fails for
	// a rate. A metric without values is left out.
	Metrics map[string]map[string]float64 `json:"metrics"`
}

// Check is a check, by its name and the groups it is in.
type Check struct {
	// Groups are the names of the groups the check is in, outermost first.
	Groups []string `json:"groups"`
	Name   string   `json:"name"`
	// Passes and Fails are how many times the check passed and failed.
	Passes int `json:"passes"`
	Fails  int `json:"fails"`
}

// Threshold is a threshold of the test, and whether it held.
type Threshold struct {
	Metric    string `json:"metric"`
	Threshold string `json:"threshold"`
	OK        bool   `json:"ok"`
}

// Duration is how long k6 ran the test.
func (s Summary) Duration() time.Duration {
	return time.Duration(s.DurationMs * float64(time.Millisecond))
}

// ChecksPassed and ChecksFailed are how many times the checks passed and
// failed.
func (s Summary) ChecksPassed() int { return s.sumChecks(func(c Check) int { return c.Passes }) }
func (s Summary) ChecksFailed() int { return s.sumChecks(func(c Check) int { return c.Fails }) }

func (s Summary) sumChecks(f func(Check) int) int {
	n := 0
	for _, c := range s.Checks {
		n += f(c)
	}
	return n
}

// Requests is how many HTTP requests the test sent.
func (s Summary) Requests() int { return int(s.Metrics["http_reqs"]["count"]) }

// FailedRequests is how many of the HTTP requests k6 counts as failed in
// http_req_failed: by default those that got no response, or a status that
// is not 2xx or 3xx. A test that expects a 4xx gets one of those.
func (s Summary) FailedRequests() int {
	// http_req_failed is a rate, where a failed request is a pass.
	return int(s.Metrics["http_req_failed"]["passes"])
}

// summaryWriter is the output of k6, or of the runner pods. It takes out
// the summary line and keeps the summary, and writes the other lines to
// out.
type summaryWriter struct {
	out io.Writer

	mu      sync.Mutex
	partial []byte
	summary *Summary
	err     error
}

// newSummaryWriter writes the lines without a summary to out, which may be
// nil to drop them.
func newSummaryWriter(out io.Writer) *summaryWriter {
	if out == nil {
		out = io.Discard
	}
	return &summaryWriter{out: out}
}

func (w *summaryWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.partial = append(w.partial, p...)
	for {
		i := bytes.IndexByte(w.partial, '\n')
		if i < 0 {
			break
		}
		line := w.partial[:i+1]
		w.partial = w.partial[i+1:]
		if err := w.line(line); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// Close handles a last line without a newline.
func (w *summaryWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.partial) == 0 {
		return nil
	}
	line := w.partial
	w.partial = nil
	return w.line(line)
}

func (w *summaryWriter) line(line []byte) error {
	i := bytes.Index(line, []byte(summaryMarker))
	if i < 0 {
		_, err := w.out.Write(line)
		return err
	}
	var s Summary
	if err := json.Unmarshal(bytes.TrimSpace(line[i+len(summaryMarker):]), &s); err != nil {
		w.err = err
		return nil
	}
	w.summary, w.err = &s, nil
	return nil
}

// Summary is the last summary written, or nil, with the error from reading
// the last summary line when it could not be read.
func (w *summaryWriter) Summary() (*Summary, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.summary, w.err
}

// checkName is the name of a check with its groups, e.g.
// "Some group > Status is 200".
func checkName(c Check) string {
	return strings.Join(append(append([]string{}, c.Groups...), c.Name), " > ")
}
