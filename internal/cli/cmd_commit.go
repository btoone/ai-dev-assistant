// internal/cli/cmd_commit.go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "Generate a conventional commit message from staged diff",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Generating commit message (stub)")
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
