package main

import (
	"log"

	"github.com/btoone/ai-dev-assistant/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		log.Fatal(err)
	}
}
