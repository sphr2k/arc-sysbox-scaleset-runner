package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateReadsAppKeyFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "app.pem")
	if err := os.WriteFile(f, []byte("pem"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := Config{RegistrationURLs: []string{"https://github.com/o/r"}, ScaleSetName: "s", GitHubAppKeyFile: f,
		Runner: RunnerConfig{Image: "i", CPUs: 1, MemoryMiB: 1}}
	c.GitHubApp.ClientID, c.GitHubApp.InstallationID = "id", 1
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.GitHubApp.PrivateKey != "pem" {
		t.Fatalf("private key = %q", c.GitHubApp.PrivateKey)
	}
}

func TestValidateURLs(t *testing.T) {
	base := func(urls ...string) Config {
		return Config{RegistrationURLs: urls, ScaleSetName: "s", Token: "t",
			Runner: RunnerConfig{Image: "i", CPUs: 1, MemoryMiB: 1}}
	}
	tests := []struct {
		name    string
		urls    []string
		wantErr bool
	}{
		{"single", []string{"https://github.com/o/a"}, false},
		{"multiple", []string{"https://github.com/o/a", "https://github.com/o/b"}, false},
		{"none", nil, true},
		{"duplicate", []string{"https://github.com/o/a", "https://github.com/o/a"}, true},
		{"not a URL", []string{"o/a"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := base(tt.urls...)
			if err := c.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRepoName(t *testing.T) {
	got, err := repoName("https://github.com/sphr2k/foo")
	if err != nil {
		t.Fatal(err)
	}
	if got != "sphr2k/foo" {
		t.Fatalf("repoName = %q, want sphr2k/foo", got)
	}
}
