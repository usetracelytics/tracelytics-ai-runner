package config

import (
	"flag"
	"os"
	"strconv"
)

type Config struct {
	Mode                 string // "rca" or "remediation"
	IssueID              string
	ProjectID            string
	OrganizationID       string
	GitHubInstallationID int64
	RepoFullName         string // e.g. "usetracelytics/tracelytics-laravel"
	CommitSHA            string // e.g. "main" or "a1b2c3d"
	FilePath             string // e.g. "app/Http/Controllers/OrderController.php"
	LineNumber           int
	APIEndpoint          string // BFF API endpoint for callback
	AIProvider           string // "gemini", "openai", "ollama"
	AIModelName          string // e.g. "gemini-1.5-flash"
	AIAPIKey             string
	GitHubPrivateKeyPath string
}

func LoadConfig() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.Mode, "mode", getEnv("MODE", "rca"), "Execution mode: rca or remediation")
	flag.StringVar(&cfg.IssueID, "issue-id", getEnv("ISSUE_ID", ""), "Issue UUID")
	flag.StringVar(&cfg.ProjectID, "project-id", getEnv("PROJECT_ID", ""), "Project UUID")
	flag.StringVar(&cfg.OrganizationID, "organization-id", getEnv("ORGANIZATION_ID", ""), "Organization UUID")
	
	instIDStr := getEnv("GITHUB_INSTALLATION_ID", "0")
	var instID int64
	flag.Int64Var(&instID, "github-installation-id", 0, "GitHub Installation ID")
	if instID != 0 {
		cfg.GitHubInstallationID = instID
	} else {
		cfg.GitHubInstallationID, _ = strconv.ParseInt(instIDStr, 10, 64)
	}

	flag.StringVar(&cfg.RepoFullName, "repo-full-name", getEnv("REPO_FULL_NAME", ""), "Full GitHub repo name owner/repo")
	flag.StringVar(&cfg.CommitSHA, "commit-sha", getEnv("COMMIT_SHA", "main"), "Commit SHA or target branch")
	flag.StringVar(&cfg.FilePath, "file-path", getEnv("FILE_PATH", ""), "Target stacktrace file path")
	flag.IntVar(&cfg.LineNumber, "line-number", getEnvAsInt("LINE_NUMBER", 0), "Target stacktrace line number")
	flag.StringVar(&cfg.APIEndpoint, "api-endpoint", getEnv("API_ENDPOINT", "http://localhost:8080"), "Tracelytics BFF API endpoint")
	flag.StringVar(&cfg.AIProvider, "ai-provider", getEnv("AI_PROVIDER", "gemini"), "AI Provider: gemini, openai, ollama")
	flag.StringVar(&cfg.AIModelName, "ai-model-name", getEnv("AI_MODEL_NAME", "gemini-1.5-flash"), "AI Model name")
	flag.StringVar(&cfg.AIAPIKey, "ai-api-key", getEnv("AI_API_KEY", ""), "AI Provider API Key")
	flag.StringVar(&cfg.GitHubPrivateKeyPath, "github-private-key-path", getEnv("GITHUB_PRIVATE_KEY_PATH", "/Users/bariseser/Desktop/tracelytics/tracelytics-dev.2026-08-04.private-key.pem"), "Path to GitHub App .pem private key")

	flag.Parse()
	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	str := getEnv(key, "")
	if val, err := strconv.Atoi(str); err == nil {
		return val
	}
	return fallback
}
