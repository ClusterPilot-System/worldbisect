package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ClusterPilot-System/worldbisect/internal/config"
)

func TestInitWritesHashedTokenOnly(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config.json")
	dataDir := filepath.Join(root, "data")
	var output bytes.Buffer
	if err := run([]string{"init", "--config", configPath, "--data-dir", dataDir}, &output, &output); err != nil {
		t.Fatal(err)
	}
	text := output.String()
	marker := "Initial bearer token (shown once): "
	index := strings.Index(text, marker)
	if index < 0 {
		t.Fatalf("missing token in output: %s", text)
	}
	token := strings.TrimSpace(text[index+len(marker):])
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(content, []byte(token)) {
		t.Fatal("raw token persisted in config")
	}
	var cfg config.Config
	if err := json.Unmarshal(content, &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Tokens) != 1 || cfg.Tokens[0].Hash == "" {
		t.Fatal("hashed token missing")
	}
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o", info.Mode().Perm())
	}
}

func TestHelpExitsSuccessfullyWithoutInitializing(t *testing.T) {
	for _, command := range []string{"init", "run"} {
		for _, help := range []string{"-h", "--help"} {
			t.Run(command+"/"+help, func(t *testing.T) {
				configPath := filepath.Join(t.TempDir(), "config.json")
				var stdout, stderr bytes.Buffer
				if err := run([]string{command, "--config", configPath, help}, &stdout, &stderr); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(stdout.String(), "Usage: worldbisectd "+command) || !strings.Contains(stdout.String(), "-config") {
					t.Fatalf("missing command help: %q", stdout.String())
				}
				if stderr.Len() != 0 {
					t.Fatalf("unexpected stderr: %q", stderr.String())
				}
				if _, err := os.Stat(configPath); !os.IsNotExist(err) {
					t.Fatalf("help created configuration or stat failed: %v", err)
				}
			})
		}
	}
	for _, help := range []string{"-h", "--help"} {
		var stdout, stderr bytes.Buffer
		if err := run([]string{help}, &stdout, &stderr); err != nil || !strings.Contains(stdout.String(), "usage: worldbisectd") || stderr.Len() != 0 {
			t.Fatalf("root help %q: stdout=%q stderr=%q err=%v", help, stdout.String(), stderr.String(), err)
		}
	}
}

func TestInvalidDaemonFlagStillFails(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"run", "--unknown"}, &stdout, &stderr); err == nil {
		t.Fatal("invalid flag unexpectedly succeeded")
	}
}

func TestDaemonRejectsPositionalArgumentsBeforeSideEffects(t *testing.T) {
	for _, command := range []string{"init", "run"} {
		t.Run(command, func(t *testing.T) {
			root := t.TempDir()
			configPath := filepath.Join(root, "config.json")
			dataDir := filepath.Join(root, "data")
			var stdout, stderr bytes.Buffer
			args := []string{command, "--config", configPath}
			if command == "init" {
				args = append(args, "--data-dir", dataDir)
			}
			args = append(args, "unexpected")
			err := run(args, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), "does not accept positional arguments") {
				t.Fatalf("unexpected result: stdout=%q stderr=%q err=%v", stdout.String(), stderr.String(), err)
			}
			if stdout.Len() != 0 || stderr.Len() != 0 {
				t.Fatalf("output before rejecting arguments: stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
			for _, path := range []string{configPath, dataDir} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("unexpected side effect at %s: %v", path, err)
				}
			}
		})
	}
}
