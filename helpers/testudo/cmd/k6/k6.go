// Package k6 is testudo k6: the commands that make the manifests for the K6
// tests. It is only in the full build of testudo.
package k6

import "github.com/spf13/cobra"

// NewCmd groups the commands for the K6 tests.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "k6",
		Short: "Make the manifests that run the K6 tests in the k6 cluster",
		Long: `Make the Kubernetes manifests that run the K6 tests in the k6 cluster, from
config files such as functional.yaml, smoke.yaml and breakpoint.yaml under K6/.`,
	}
	cmd.AddCommand(newK6GenerateCmd())
	return cmd
}
