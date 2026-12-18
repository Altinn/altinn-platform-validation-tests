// Package k6 is testudo k6: the commands that make the manifests for the K6
// tests and apply them, and run the run-all.js of test folders. It is only in
// the full build of testudo.
package k6

import "github.com/spf13/cobra"

// NewCmd groups the commands for the K6 tests.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "k6",
		Short: "Make and apply the manifests that run the K6 tests in the k6 cluster, and run test folders",
		Long: `Make the Kubernetes manifests that run the K6 tests in the k6 cluster, from
config files such as functional.yaml, smoke.yaml and breakpoint.yaml under K6/,
and apply them. Run the run-all.js of test folders, on this machine or in the
k6 cluster, and sum up the results.`,
	}
	cmd.AddCommand(newK6GenerateCmd(), newK6ApplyCmd(), newK6RunAllCmd())
	return cmd
}
