package k6runall

import (
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
	"time"
)

// WriteReport writes the summary of the run to w: the totals, a line for each
// run-all.js, and why each one that failed failed.
func WriteReport(w io.Writer, r Report) error {
	ew := &errWriter{w: w}
	var checks, checksFailed, requests, requestsFailed, errors int
	for _, res := range r.Results {
		if s := res.Summary; s != nil {
			checks += s.ChecksPassed() + s.ChecksFailed()
			checksFailed += s.ChecksFailed()
			requests += s.Requests()
			requestsFailed += s.FailedRequests()
			errors += s.Errors()
		}
	}
	environment := r.Environment
	if environment == "" {
		environment = "unknown (ENVIRONMENT is not set)"
	}
	where := "on this machine"
	if r.InKubernetes {
		where = "in the k6 cluster"
	}
	failed := r.Failed()

	ew.printf("\ntestudo k6 run-all summary\n")
	tw := tabwriter.NewWriter(ew, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "  environment:\t%s\n", environment)
	fmt.Fprintf(tw, "  ran:\t%s\n", where)
	fmt.Fprintf(tw, "  duration:\t%s\n", formatDuration(r.Duration))
	fmt.Fprintf(tw, "  run-all.js:\t%d ran, %d passed, %d failed\n", len(r.Results), len(r.Results)-failed, failed)
	fmt.Fprintf(tw, "  checks:\t%d ran, %d passed, %d failed\n", checks, checks-checksFailed, checksFailed)
	fmt.Fprintf(tw, "  HTTP requests:\t%d sent, %d failed\n", requests, requestsFailed)
	fmt.Fprintf(tw, "  errors:\t%d\n", errors)
	_ = tw.Flush()

	if len(r.Results) == 0 {
		return ew.err
	}
	ew.printf("\n")
	tw = tabwriter.NewWriter(ew, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "RESULT\tCHECKS\tFAILED\tREQUESTS\tFAILED\tERRORS\tDURATION\tFOLDER")
	for _, res := range r.Results {
		result := "passed"
		if !res.Passed() {
			result = "FAILED"
		}
		cols := []string{"-", "-", "-", "-", "-"}
		duration := res.Duration
		if s := res.Summary; s != nil {
			cols = []string{
				strconv.Itoa(s.ChecksPassed() + s.ChecksFailed()),
				strconv.Itoa(s.ChecksFailed()),
				strconv.Itoa(s.Requests()),
				strconv.Itoa(s.FailedRequests()),
				strconv.Itoa(s.Errors()),
			}
			duration = s.Duration()
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", result, cols[0], cols[1], cols[2], cols[3], cols[4], formatDuration(duration), res.Folder)
	}
	_ = tw.Flush()

	for _, res := range r.Results {
		problems := res.Problems()
		if len(problems) == 0 {
			continue
		}
		ew.printf("\nFAILED: %s", res.Folder)
		if res.TestRun != "" {
			ew.printf(" (TestRun %s, namespace %s)", res.TestRun, res.Namespace)
		}
		ew.printf("\n")
		for _, p := range problems {
			ew.printf("  - %s\n", p)
		}
	}
	return ew.err
}

// formatDuration is d to a tenth of a second.
func formatDuration(d time.Duration) string {
	return d.Round(100 * time.Millisecond).String()
}

// errWriter keeps the first error, so the report is written without a check
// after each line.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) Write(p []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}
	n, err := e.w.Write(p)
	e.err = err
	return n, err
}

func (e *errWriter) printf(format string, args ...any) {
	fmt.Fprintf(e, format, args...)
}
