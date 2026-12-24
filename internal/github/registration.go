package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiVersion = "2026-03-10"

type RegistrationTokenProvider interface {
	CreateRegistrationToken(ctx context.Context, repository string) (string, error)
}

type RegistrationClient struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewRegistrationClient(baseURL, token string, client *http.Client) *RegistrationClient {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &RegistrationClient{baseURL: strings.TrimRight(baseURL, "/"), token: token, client: client}
}

func (c *RegistrationClient) CreateRegistrationToken(ctx context.Context, repository string) (string, error) {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("repository must be owner/repository, got %q", repository)
	}
	for _, part := range parts {
		if strings.Contains(part, "..") || strings.ContainsAny(part, "\\?#") {
			return "", errors.New("repository contains invalid path characters")
		}
	}

	endpoint := c.baseURL + "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1]) + "/actions/runners/registration-token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader([]byte("{}")))
	if err != nil {
		return "", fmt.Errorf("create registration-token request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request registration token: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", fmt.Errorf("read registration-token response: %w", err)
	}
	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("GitHub registration-token API returned %s: %s", resp.Status, safeBody(body))
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("decode registration-token response: %w", err)
	}
	if strings.TrimSpace(result.Token) == "" {
		return "", errors.New("GitHub registration-token response did not contain a token")
	}
	return result.Token, nil
}

func safeBody(body []byte) string {
	message := strings.TrimSpace(string(body))
	if len(message) > 512 {
		message = message[:512]
	}
	return message
}
