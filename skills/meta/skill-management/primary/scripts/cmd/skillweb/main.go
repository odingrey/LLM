//go:build ignore

// Package main runs the skillweb localhost dashboard server for LLM2 Skill Manager.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"example.com/llm/skill-manager/scripts/cmd/skillweb"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(skillweb.RunContext(ctx, nil, os.Stdout, os.Stderr, os.Args[1:]))
}
