package main

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"

	"github.com/actions/scaleset"
)

type Config struct {
	RegistrationURLs []string
	MaxRunners       int
	MinRunners       int
	ScaleSetName     string
	Labels           []string
	RunnerGroup      string
	GitHubApp        scaleset.GitHubAppAuth
	GitHubAppKeyFile string
	Token            string
	Runner           RunnerConfig
	LogLevel         string
	LogFormat        string
}

func (c *Config) defaults() {
	if c.RunnerGroup == "" {
		c.RunnerGroup = scaleset.DefaultRunnerGroup
	}
}

func (c *Config) Validate() error {
	c.defaults()

	if c.GitHubAppKeyFile != "" {
		key, err := os.ReadFile(c.GitHubAppKeyFile)
		if err != nil {
			return fmt.Errorf("read app private key file: %w", err)
		}
		c.GitHubApp.PrivateKey = string(key)
	}

	if len(c.RegistrationURLs) == 0 {
		return fmt.Errorf("at least one registration URL is required, e.g. 'https://github.com/org/repo'")
	}
	seen := make(map[string]bool, len(c.RegistrationURLs))
	for _, registrationURL := range c.RegistrationURLs {
		if _, err := url.ParseRequestURI(registrationURL); err != nil {
			return fmt.Errorf("invalid registration URL %q: %w, it should be the full URL of where you want to register your scale set, e.g. 'https://github.com/org/repo'", registrationURL, err)
		}
		if seen[registrationURL] {
			return fmt.Errorf("duplicate registration URL %q", registrationURL)
		}
		seen[registrationURL] = true
	}

	appError := c.GitHubApp.Validate()
	if c.Token == "" && appError != nil {
		return fmt.Errorf("no credentials provided: either GitHub App (client id, installation id and private key) (recommended) or a Personal Access Token are required")
	}

	if c.ScaleSetName == "" {
		return fmt.Errorf("scale set name is required")
	}
	for i, label := range c.Labels {
		if strings.TrimSpace(label) == "" {
			return fmt.Errorf("label at index %d is empty", i)
		}
	}
	if c.MaxRunners < c.MinRunners {
		return fmt.Errorf("max runners cannot be less than min-runners")
	}
	if c.RunnerGroup == "" {
		return fmt.Errorf("runner group is required")
	}
	if c.Runner.Image == "" {
		return fmt.Errorf("runner image is required")
	}
	if c.Runner.CPUs <= 0 || c.Runner.MemoryMiB <= 0 {
		return fmt.Errorf("cpus and memory-mib must be positive")
	}
	return nil
}

// systemInfo serves as a base system info
func systemInfo(scaleSetID int) scaleset.SystemInfo {
	return scaleset.SystemInfo{
		System:     "arc-sysbox-scaleset-runner",
		Subsystem:  "arc-sysbox-scaleset-runner",
		CommitSHA:  "NA",    // You can leverage build flags to set commit SHA
		Version:    "0.1.0", // You can leverage build flags to set version
		ScaleSetID: scaleSetID,
	}
}

// ScalesetClient returns a client for registrationURL, one per scale set.
func (c *Config) ScalesetClient(registrationURL string) (*scaleset.Client, error) {
	if err := c.GitHubApp.Validate(); err == nil {
		return scaleset.NewClientWithGitHubApp(
			scaleset.ClientWithGitHubAppConfig{
				GitHubConfigURL: registrationURL,
				GitHubAppAuth:   c.GitHubApp,
				SystemInfo:      systemInfo(0),
			},
		)
	}

	return scaleset.NewClientWithPersonalAccessToken(
		scaleset.NewClientWithPersonalAccessTokenConfig{
			GitHubConfigURL:     registrationURL,
			PersonalAccessToken: c.Token,
			SystemInfo:          systemInfo(0),
		},
	)
}

func (c *Config) Logger() *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(c.LogLevel) {
	case "debug":
		lvl = slog.LevelDebug
	case "info":
		lvl = slog.LevelInfo
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	switch c.LogFormat {
	case "json":
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     lvl,
		}))
	case "text":
		return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     lvl,
		}))
	default:
		return slog.New(slog.DiscardHandler)
	}
}

// BuildLabels returns the labels to use for the runner scale set.
// If custom labels are provided, those are used; otherwise, the scale set name is used as the label.
func (c *Config) BuildLabels() []scaleset.Label {
	if len(c.Labels) > 0 {
		labels := make([]scaleset.Label, len(c.Labels))
		for i, name := range c.Labels {
			labels[i] = scaleset.Label{Name: strings.TrimSpace(name)}
		}
		return labels
	}
	return []scaleset.Label{{Name: c.ScaleSetName}}
}

// repoName returns "owner/name" for a repository URL such as https://github.com/owner/name.
func repoName(registrationURL string) (string, error) {
	u, err := url.ParseRequestURI(registrationURL)
	if err != nil {
		return "", fmt.Errorf("parse registration URL: %w", err)
	}
	return strings.Trim(u.Path, "/"), nil
}
