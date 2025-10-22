package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/btoone/ai-dev-assistant/internal/llm"
)

func init() {
	cmd := &cobra.Command{
		Use:   "ask <question>",
		Short: "Ask a question (uses selected LLM provider)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := strings.Join(args, " ")

			client, err := llm.NewClientFromConfig()
			if err != nil {
				return err
			}

			fmt.Printf("🤖 Using provider: %s / %s\n\n", viper.GetString("provider"), viper.GetString("model"))
			answer, err := client.Chat(q)
			if err != nil {
				return err
			}

			fmt.Printf("🧠 %s\n", answer)
			return nil
		},
	}
	RootCmd().AddCommand(cmd)
}
