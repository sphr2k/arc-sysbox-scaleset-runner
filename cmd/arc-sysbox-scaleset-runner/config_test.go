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
	c := Config{RegistrationURL: "https://github.com/o/r", ScaleSetName: "s", GitHubAppKeyFile: f,
		Runner: RunnerConfig{Image: "i", CPUs: 1, MemoryMiB: 1}}
	c.GitHubApp.ClientID, c.GitHubApp.InstallationID = "id", 1
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.GitHubApp.PrivateKey != "pem" {
		t.Fatalf("private key = %q", c.GitHubApp.PrivateKey)
	}
}
