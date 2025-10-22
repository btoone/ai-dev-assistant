// internal/cli/cmd_ask.go
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "ask <question>",
		Short: "Ask a question about the current repo (uses embeddings + RAG)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := strings.Join(args, " ")
			fmt.Printf("Asking: %s (stub)\n", q)
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
