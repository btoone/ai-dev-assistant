// internal/cli/cmd_suggest_tests.go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "suggest-tests <file>",
		Short: "Suggest unit tests for a code file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Suggesting tests for: %s (stub)\n", args[0])
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
