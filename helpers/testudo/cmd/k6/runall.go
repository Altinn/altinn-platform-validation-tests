package k6

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/k6manifest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/k6runall"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tools"
)

// k6RunAllDir is the folder k6 run-all writes the k6 archives and the
// manifests to, in the folder it runs in.
const k6RunAllDir = ".run-all"

func newK6RunAllCmd() *cobra.Command {
	var environment, namespace, kubeContext string
	var secrets []string
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "run-all --environment <environment> <folder>... [-- <k6 arguments>]",
		Short: "Run the run-all.js of one or more test folders in the k6 cluster, and sum up the results",
		Long: `Run the run-all.js in each folder as a TestRun in the k6 cluster, in
--environment, and print a summary when all have run: how many run-all.js ran,
passed and failed, how many checks ran, passed and failed, the HTTP requests,
and why each run-all.js that failed failed. A run-all.js runs every test in
its folder once. The folders run one after the other. testudo exits with a
non-zero code when one of them failed.

A run-all.js fails when a check fails, a threshold is crossed, no check ran, or
the TestRun fails. A failed HTTP request alone does not fail it, since some
tests expect an error status.

Each run-all.js exports the handleSummary in K6/summary.js, which prints the
k6 summary and a line testudo reads from the logs of the runner. Run testudo
from the root of the repository. k6 and kubectl must be on PATH, with access
to the cluster.

The namespace is the one in the config files in the folder and the folders
below it; --namespace picks another. The test gets the secrets those config
files give their tests in the environment, the token generator credentials,
and those given with --secret. A secret that does not exist in the namespace
is left out. The k6 archive and the manifests go to .run-all/, which is
emptied first. The logs of the runner are printed while it runs, and testudo
waits up to --timeout for each run-all.js. Its metrics are not sent to
Prometheus, so the run does not show in Grafana.

Arguments after -- are given to k6.`,
		Example: `  testudo k6 run-all --environment at23 K6/api/tests/access-management/enduser/activity-log
  testudo k6 run-all --environment at23 K6/api/tests/register K6/api/tests/resource-registry -- --quiet
  testudo k6 run-all --environment tt02 --context k6tests-cluster --secret my-secret K6/api/tests/authentication`,
		Args: func(cmd *cobra.Command, args []string) error {
			n := len(args)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				n = dash
			}
			if n < 1 {
				return fmt.Errorf("%w: expected one or more folders", errs.Invalid)
			}
			if !slices.Contains(k6manifest.Environments, environment) {
				return fmt.Errorf("%w: --environment must be one of %s, got %q", errs.Invalid, strings.Join(k6manifest.Environments, ", "), environment)
			}
			if timeout <= 0 {
				return fmt.Errorf("%w: --timeout must be more than 0, got %s", errs.Invalid, timeout)
			}
			return nil
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return tools.Require("k6", "kubectl")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			folders, k6Args := args, []string(nil)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				folders, k6Args = args[:dash], args[dash:]
			}
			r := k6runall.Runner{
				Folders:       folders,
				K6Args:        k6Args,
				Environment:   environment,
				Namespace:     namespace,
				Secrets:       secrets,
				Kubectl:       k6manifest.NewKubectl(kubeContext),
				WorkDirectory: k6RunAllDir,
				Timeout:       timeout,
				Out:           cmd.OutOrStdout(),
			}
			report, err := r.Run(cmd.Context())
			if report.Results == nil && err != nil {
				return err
			}
			if werr := k6runall.WriteReport(cmd.OutOrStdout(), report); werr != nil {
				return werr
			}
			if err != nil {
				return err
			}
			if failed := report.Failed(); failed > 0 {
				return fmt.Errorf("%d of %d run-all.js failed", failed, len(report.Results))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&environment, "environment", "", "the environment to run the tests in: "+strings.Join(k6manifest.Environments, ", "))
	cmd.Flags().StringVar(&namespace, "namespace", "", "the namespace of the tests (default: the one in the config files of the folder)")
	cmd.Flags().StringArrayVar(&secrets, "secret", nil, "another secret for the tests; can be given more than once")
	cmd.Flags().StringVar(&kubeContext, "context", "", "the kubeconfig context to use (default: the current context)")
	cmd.Flags().DurationVar(&timeout, "timeout", defaultApplyTimeout, "how long to wait for each run-all.js")
	return cmd
}
