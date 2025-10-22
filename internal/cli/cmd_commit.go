package cli

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/btoone/ai-dev-assistant/internal/llm"
)

func init() {
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "Generate a Conventional Commit message from staged changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("🧠 Generating commit message...\n")

			diff, err := getGitDiff()
			if err != nil {
				return fmt.Errorf("failed to get git diff: %w", err)
			}

			if strings.TrimSpace(diff) == "" {
				return fmt.Errorf("no staged changes found — please stage files first")
			}

			client, err := llm.NewClientFromConfig()
			if err != nil {
				return err
			}

			prompt := buildCommitPrompt(diff)
			fmt.Printf("🤖 Using %s / %s\n\n", viper.GetString("provider"), viper.GetString("model"))

			message, err := client.Chat(prompt)
			if err != nil {
				return err
			}

			message = strings.TrimSpace(message)
			fmt.Println("✅ Suggested commit message:\n")
			fmt.Printf("   %s\n\n", message)

			return nil
		},
	}

	RootCmd().AddCommand(cmd)
}

func getGitDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--staged")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	return out.String(), err
}

func buildCommitPrompt(diff string) string {
	return fmt.Sprintf(`
You are a senior software engineer generating Conventional Commit messages.

Analyze the following staged git diff and return a concise commit message 
following this pattern: <type>(optional scope): <short summary>

Valid types include: feat, fix, refactor, test, docs, chore.

Diff:
---
%s
---
Respond with only the commit message.`, diff)
}
