// internal/cli/cmd_explain.go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "explain <file>",
		Short: "Explain a code file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Explaining file: %s (stub)\n", args[0])
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
