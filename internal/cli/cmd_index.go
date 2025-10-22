// internal/cli/cmd_index.go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "index [path]",
		Short: "Index repo files into the vector store",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			fmt.Printf("Indexing %s (stub)\n", path)
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
