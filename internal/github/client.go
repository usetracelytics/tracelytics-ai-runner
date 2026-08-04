package github

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"tracelytics-ai-runner/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

type GitHubClient struct {
	cfg *config.Config
}

func NewGitHubClient(cfg *config.Config) *GitHubClient {
	return &GitHubClient{cfg: cfg}
}

// GenerateAppJWT generates signed RS256 JWT for GitHub App
func (c *GitHubClient) GenerateAppJWT() (string, error) {
	keyPath := c.cfg.GitHubPrivateKeyPath
	if keyPath == "" {
		return "", errors.New("github private key path is empty")
	}

	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read private key: %w", err)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return "", errors.New("invalid pem block")
	}

	var parsedKey interface{}
	if parsedKey, err = x509.ParsePKCS1PrivateKey(block.Bytes); err != nil {
		if parsedKey, err = x509.ParsePKCS8PrivateKey(block.Bytes); err != nil {
			return "", fmt.Errorf("failed to parse rsa private key: %w", err)
		}
	}

	rsaKey, ok := parsedKey.(*rsa.PrivateKey)
	if !ok {
		return "", errors.New("key is not rsa private key")
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(10 * time.Minute).Unix(),
		"iss": "4483415", // GitHub App ID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(rsaKey)
}

// GetInstallationAccessToken gets 1-hour token for cloning & PR creation
func (c *GitHubClient) GetInstallationAccessToken() (string, error) {
	if c.cfg.GitHubInstallationID == 0 {
		return "", errors.New("github installation id is 0")
	}

	jwtToken, err := c.GenerateAppJWT()
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://api.github.com/app/installations/%d/access_tokens", c.cfg.GitHubInstallationID)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github token error (%d): %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	return tokenResp.Token, nil
}

// CloneRepository clones the GitHub repo into target Dir using installation access token
func (c *GitHubClient) CloneRepository(targetDir string) error {
	token, err := c.GetInstallationAccessToken()
	if err != nil {
		slog.Warn("could not fetch installation token, skipping git clone in mock mode", "error", err)
		return os.MkdirAll(targetDir, 0755)
	}

	cloneURL := fmt.Sprintf("https://x-access-token:%s@github.com/%s.git", token, c.cfg.RepoFullName)
	slog.Info("cloning github repository in sandbox container", "repo", c.cfg.RepoFullName, "target", targetDir)

	cmd := exec.Command("git", "clone", "--depth", "1", cloneURL, targetDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed (%w): %s", err, string(output))
	}

	return nil
}

// CreatePullRequest opens an automated Pull Request on GitHub
func (c *GitHubClient) CreatePullRequest(headBranch, baseBranch, title, body string) (string, error) {
	token, err := c.GetInstallationAccessToken()
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/pulls", c.cfg.RepoFullName)
	payload := map[string]string{
		"title": title,
		"head":  headBranch,
		"base":  baseBranch,
		"body":  body,
	}

	jsonPayload, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonPayload)))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("github pr creation error (%d): %s", resp.StatusCode, string(respBody))
	}

	var prResp struct {
		HTMLURL string `json:"html_url"`
		Number  int    `json:"number"`
	}
	_ = json.Unmarshal(respBody, &prResp)

	return prResp.HTMLURL, nil
}
