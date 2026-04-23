package main

import (
	"log"

	"apmsimpleagent/agent-go/internal/agent"
	"apmsimpleagent/agent-go/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	runner, err := agent.NewRunner(cfg)
	if err != nil {
		log.Fatalf("runner error: %v", err)
	}

	runner.RunForever()
}

