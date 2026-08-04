package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"tracelytics-ai-runner/internal/config"
	"tracelytics-ai-runner/internal/github"
	"tracelytics-ai-runner/internal/llm"
)

type RCARunner struct {
	cfg *config.Config
	gh  *github.GitHubClient
}

func NewRCARunner(cfg *config.Config, gh *github.GitHubClient) *RCARunner {
	return &RCARunner{cfg: cfg, gh: gh}
}

func (r *RCARunner) Run(ctx context.Context) error {
	slog.Info("starting isolated RCA container job",
		"issue_id", r.cfg.IssueID,
		"repo", r.cfg.RepoFullName,
		"file", r.cfg.FilePath,
	)

	// 1. Ephemeral Workspace Directory
	workspaceDir := filepath.Join(os.TempDir(), "ai_runner_workspace_"+r.cfg.IssueID)
	defer os.RemoveAll(workspaceDir)

	// 2. Clone repository if repo is provided
	if r.cfg.RepoFullName != "" {
		if err := r.gh.CloneRepository(workspaceDir); err != nil {
			slog.Warn("git clone warning, continuing with inline stacktrace context", "error", err)
		}
	}

	// 3. Read source code snippet from target file if present
	codeSnippet := ""
	if r.cfg.FilePath != "" {
		targetFile := filepath.Join(workspaceDir, r.cfg.FilePath)
		if content, err := os.ReadFile(targetFile); err == nil {
			codeSnippet = string(content)
			slog.Info("successfully read target source code file from sandbox workspace", "file", r.cfg.FilePath)
		}
	}

	// 4. Run LLM Factory Inference
	provider := llm.BuildProvider(r.cfg)
	rcaReq := &llm.RCARequest{
		IssueID:     r.cfg.IssueID,
		Culprit:     r.cfg.FilePath,
		CodeContext: codeSnippet,
	}

	rcaResp, err := provider.AnalyzeRCA(ctx, rcaReq)
	if err != nil {
		return fmt.Errorf("rca llm inference failed: %w", err)
	}

	slog.Info("successfully generated rca report in sandbox container",
		"summary", rcaResp.Summary,
		"confidence", rcaResp.ConfidenceScore,
		"tokens", rcaResp.TokensUsed,
	)

	// 5. Post RCA Report back to BFF API / Database Callback Endpoint
	return r.sendCallbackToAPI(rcaResp)
}

func (r *RCARunner) sendCallbackToAPI(resp *llm.RCAResponse) error {
	apiURL := fmt.Sprintf("%s/v1/issues/%s/rca-callback", r.cfg.APIEndpoint, r.cfg.IssueID)
	jsonPayload, _ := json.Marshal(resp)

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		slog.Warn("failed to send rca callback to bff api", "url", apiURL, "error", err)
		return nil // Don't crash container if local API callback endpoint is unreachable
	}
	defer res.Body.Close()

	slog.Info("sent rca container results to bff api callback successfully", "status", res.StatusCode)
	return nil
}
