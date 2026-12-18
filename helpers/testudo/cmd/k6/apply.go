package k6

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/k6manifest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tools"
)

// defaultApplyTimeout is how long apply waits for each test, when they are
// applied one at a time.
const defaultApplyTimeout = 30 * time.Minute

func newK6ApplyCmd() *cobra.Command {
	var sequential, follow bool
	var timeout time.Duration
	var kubeContext string
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Start the tests k6 generate made, in the k6 cluster",
		Long: `Apply the manifests testudo k6 generate wrote to .dist/, and so start the
tests in the k6 cluster. Run it in the folder k6 generate ran in. kubectl must
be on PATH, with access to the cluster.

By default the tests are applied all at once, as
kubectl apply --server-side -f .dist/ -R does, and apply returns when they are
applied.

With run: sequential in the config file, or with --sequential, the tests are
applied one at a time, in the order of the config file: apply waits until the
TestRun of a test has finished before it applies the next. A test that ends in
stage error, or does not finish within --timeout, is listed when apply is done,
and the next test is applied. A test that does not finish in time is left
running. apply then exits with a non-zero code.

--follow prints the logs of each test while it runs, which only works when the
tests are applied one at a time.`,
		Example: `  testudo k6 apply
  testudo k6 apply --sequential --follow --context k6tests-cluster`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("%w: apply takes no arguments, got %d", errs.Invalid, len(args))
			}
			if timeout <= 0 {
				return fmt.Errorf("%w: --timeout must be more than 0, got %s", errs.Invalid, timeout)
			}
			return nil
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return tools.Require("kubectl")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			a := k6manifest.Applier{
				DistDirectory: k6DistDir,
				Kubectl:       k6manifest.NewKubectl(kubeContext),
				Out:           cmd.OutOrStdout(),
				Sequential:    sequential,
				Follow:        follow,
				Timeout:       timeout,
			}
			return a.Apply(cmd.Context())
		},
	}
	cmd.Flags().BoolVar(&sequential, "sequential", false, "apply the tests one at a time, also when the config file does not say run: sequential")
	cmd.Flags().BoolVar(&follow, "follow", false, "print the logs of each test while it runs (needs the tests to be applied one at a time)")
	cmd.Flags().DurationVar(&timeout, "timeout", defaultApplyTimeout, "how long to wait for each test when they are applied one at a time")
	cmd.Flags().StringVar(&kubeContext, "context", "", "the kubeconfig context to use (default: the current context)")
	return cmd
}
