package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show current AI Dev Assistant configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("🔍 AI Dev Assistant Configuration\n")

			// Show where config file was read from (if any)
			if cfg := viper.ConfigFileUsed(); cfg != "" {
				fmt.Printf("📄 Config file: %s\n", cfg)
			} else {
				fmt.Println("📄 Config file: (none loaded)")
			}

			// Core settings
			provider := viper.GetString("provider")
			if provider == "" {
				provider = "(default: openai)"
			}

			model := viper.GetString("model")
			if model == "" {
				model = "(none set)"
			}

			fmt.Printf("🤖 Provider: %s\n", provider)
			fmt.Printf("🧠 Model: %s\n", model)

			// Check for OpenAI key
			apiKey := viper.GetString("openai_api_key")
			if apiKey != "" {
				fmt.Println("🔑 OpenAI key: [present]")
			} else if os.Getenv("OPENAI_API_KEY") != "" {
				fmt.Println("🔑 OpenAI key: [present via env OPENAI_API_KEY]")
			} else {
				fmt.Println("🔑 OpenAI key: (none found)")
			}

			fmt.Println()
			return nil
		},
	}

	RootCmd().AddCommand(cmd)
}
