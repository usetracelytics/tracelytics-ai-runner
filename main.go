package main

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"tracelytics-ai-runner/internal/config"
	"tracelytics-ai-runner/internal/github"
	"tracelytics-ai-runner/internal/runner"
)

func main() {
	// 1. Configure Structured JSON Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// 2. Load Configuration Flags & ENVs
	cfg := config.LoadConfig()

	slog.Info("starting tracelytics-ai-runner pod job",
		"mode", cfg.Mode,
		"issue_id", cfg.IssueID,
		"repo", cfg.RepoFullName,
		"provider", cfg.AIProvider,
	)

	// 3. Initialize GitHub Client
	ghClient := github.NewGitHubClient(cfg)
	ctx := context.Background()

	// 4. Route by Execution Mode
	mode := strings.ToLower(cfg.Mode)
	var err error

	switch mode {
	case "rca":
		rcaRunner := runner.NewRCARunner(cfg, ghClient)
		err = rcaRunner.Run(ctx)
	case "remediation", "auto-fix":
		remediationRunner := runner.NewRemediationRunner(cfg, ghClient)
		err = remediationRunner.Run(ctx)
	default:
		slog.Error("unknown execution mode, defaulting to rca", "mode", cfg.Mode)
		rcaRunner := runner.NewRCARunner(cfg, ghClient)
		err = rcaRunner.Run(ctx)
	}

	if err != nil {
		slog.Error("tracelytics-ai-runner job failed", "error", err)
		os.Exit(1)
	}

	slog.Info("tracelytics-ai-runner job completed successfully. Terminating container (exit 0).")
	os.Exit(0)
}
