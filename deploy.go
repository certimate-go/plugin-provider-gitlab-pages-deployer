package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type accessConfig struct {
	ServerURL string `json:"serverUrl"`
	Token     string `json:"apiToken"`
	Insecure  bool   `json:"allowInsecureConnections"`
}

type deployConfig struct {
	ProjectID string `json:"projectId"`
	Domain    string `json:"domain"`
}

func deploy(ctx context.Context, access accessConfig, config deployConfig, cert, key string, _ *slog.Logger) error {
	project := strings.TrimSpace(config.ProjectID)
	domain := strings.TrimSpace(config.Domain)
	if access.Token == "" || project == "" || domain == "" {
		return fmt.Errorf("API token, project ID and custom domain are required")
	}
	if access.ServerURL == "" {
		access.ServerURL = "https://gitlab.com"
	}
	client, err := newAPIClient(access.ServerURL, false, access.Insecure)
	if err != nil {
		return err
	}
	defer client.http.CloseIdleConnections()
	route := "/api/v4/projects/" + url.PathEscape(project) + "/pages/domains/" + url.PathEscape(domain)
	values := url.Values{"certificate": {cert}, "key": {key}}
	headers := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
	headers.Set("Private-Token", access.Token)
	response, err := client.request(ctx, http.MethodPut, route, strings.NewReader(values.Encode()), headers)
	if err != nil {
		return fmt.Errorf("update Pages domain: %w", err)
	}
	return response.checkStatus("update Pages domain")
}
