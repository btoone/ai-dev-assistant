// internal/cli/root.go
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	flagVerbose bool
	flagConfig  string
	rootCmd     = &cobra.Command{
		Use:   "ai",
		Short: "AI Dev Assistant - local repo-aware AI CLI",
		Long:  "AI Dev Assistant: index repos, ask questions, generate commits, explain files, suggest tests.",
	}
)

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVar(&flagConfig, "config", "", "config file (default: $HOME/.ai_dev_assistant.yaml)")

	// Environment + config defaults
	viper.SetEnvPrefix("AI_DEV")
	viper.AutomaticEnv() // reads AI_DEV_OPENAI_API_KEY, etc.

	// Defaults
	viper.SetDefault("store_dir", "~/.ai_dev_assistant/memory")
	viper.SetDefault("model", "gpt-4o-mini")
	viper.SetDefault("embedding_model", "text-embedding-3-small")

	// Load config on execute
	cobra.OnInitialize(func() {
		if flagConfig != "" {
			viper.SetConfigFile(flagConfig)
		} else {
			home, _ := os.UserHomeDir()
			viper.AddConfigPath(home)
			viper.SetConfigName(".ai_dev_assistant")
			viper.SetConfigType("yaml")
		}
		_ = viper.ReadInConfig() // ignore missing file
	})
}

func Execute() error {
	return rootCmd.Execute()
}

// Helper for subcommands to access config safely
func MustGetString(key string) string {
	val := viper.GetString(key)
	if val == "" {
		fmt.Fprintf(os.Stderr, "missing required config: %s\n", key)
		os.Exit(1)
	}
	return val
}

func RootCmd() *cobra.Command { return rootCmd }
