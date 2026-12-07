package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ClusterPilot-System/worldbisect/internal/artifact"
	"github.com/ClusterPilot-System/worldbisect/internal/model"
	"github.com/ClusterPilot-System/worldbisect/internal/report"
	"github.com/ClusterPilot-System/worldbisect/internal/store"
)

func TestHandoffRequiresPreviewAndConfirmation(t *testing.T) {
	dataStore, err := store.Open(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	createdAt := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	good := &model.Capture{ID: "good", CreatedAt: createdAt}
	bad := &model.Capture{ID: "bad", CreatedAt: createdAt}
	if err := dataStore.SaveCapture(good); err != nil {
		t.Fatal(err)
	}
	if err := dataStore.SaveCapture(bad); err != nil {
		t.Fatal(err)
	}
	analysis := &model.Analysis{ID: "analysis", CreatedAt: createdAt, GoodCaptureID: good.ID, BadCaptureID: bad.ID, Status: model.StatusProven}
	if err := dataStore.SaveAnalysis(analysis); err != nil {
		t.Fatal(err)
	}

	var previewOutput bytes.Buffer
	if err := run([]string{"handoff", "--store", dataStore.Root(), "--analysis", analysis.ID, "--preview"}, &previewOutput, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	var preview artifact.DiagnosticPreview
	if err := json.Unmarshal(previewOutput.Bytes(), &preview); err != nil || preview.IncidentID == "" || !preview.ConfirmationRequired {
		t.Fatalf("invalid preview: %s %v", previewOutput.String(), err)
	}

	output := filepath.Join(t.TempDir(), "handoff.wdiag")
	if err := run([]string{"handoff", "--store", dataStore.Root(), "--analysis", analysis.ID, "--output", output}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "explicit confirmation") {
		t.Fatalf("missing confirmation was accepted: %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("handoff was written without confirmation: %v", err)
	}

	var result bytes.Buffer
	if err := run([]string{"handoff", "--store", dataStore.Root(), "--analysis", analysis.ID, "--output", output, "--confirm"}, &result, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.String(), preview.IncidentID) {
		t.Fatalf("handoff result omitted incident ID: %s", result.String())
	}
}

func TestHelpCoversEveryCommand(t *testing.T) {
	for _, command := range []string{
		"capture", "compare", "explain", "export", "handoff",
		"import", "verify", "audit", "doctor", "serve", "version",
	} {
		for _, arguments := range [][]string{{"help", command}, {command, "--help"}} {
			var output bytes.Buffer
			if err := run(arguments, &output, &bytes.Buffer{}); err != nil {
				t.Fatalf("%v: %v", arguments, err)
			}
			if !strings.Contains(output.String(), "worldbisect "+command) {
				t.Fatalf("%v omitted command usage: %s", arguments, output.String())
			}
		}
	}
	for _, arguments := range [][]string{{"help", "handoff"}, {"handoff", "--help"}} {
		var output bytes.Buffer
		if err := run(arguments, &output, &bytes.Buffer{}); err != nil {
			t.Fatalf("%v: %v", arguments, err)
		}
		for _, option := range []string{"--analysis", "--preview", "--confirm"} {
			if !strings.Contains(output.String(), option) {
				t.Fatalf("%v omitted %s: %s", arguments, option, output.String())
			}
		}
	}
}

func TestCaptureAndCompareRejectArgumentsBeforeSeparator(t *testing.T) {
	for _, command := range []string{"capture", "compare"} {
		var output bytes.Buffer
		err := run([]string{command, "unexpected", "--", "true"}, &output, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "does not accept positional arguments before --") {
			t.Fatalf("%s accepted a stray argument before --: %v", command, err)
		}
		if output.Len() != 0 {
			t.Fatalf("%s printed output before rejecting a stray argument: %s", command, output.String())
		}
	}
}

func TestInvalidOutputOptionsFailBeforeSideEffects(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"capture format", []string{"capture", "--format", "xml", "--", "true"}, "unsupported capture format"},
		{"compare format", []string{"compare", "--format", "xml", "--", "true"}, "unsupported analysis format"},
		{"compare fail-on", []string{"compare", "--fail-on", "unknown", "--", "true"}, "unsupported --fail-on value"},
		{"explain format", []string{"explain", "--format", "xml", "missing"}, "unsupported analysis format"},
		{"explain fail-on", []string{"explain", "--fail-on", "unknown", "missing"}, "unsupported --fail-on value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			err := run(tt.args, &output, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want %q, got %v", tt.want, err)
			}
			if output.Len() != 0 {
				t.Fatalf("printed output before rejecting options: %s", output.String())
			}
		})
	}
}

func TestFinishAnalysisRejectsInvalidPolicyBeforeOutput(t *testing.T) {
	var output bytes.Buffer
	err := finishAnalysis(&output, &model.Analysis{Status: model.StatusUnproven}, "text", report.OutputLinks{}, "unknown")
	if err == nil || !strings.Contains(err.Error(), "unsupported --fail-on value") {
		t.Fatalf("invalid policy was accepted: %v", err)
	}
	if output.Len() != 0 {
		t.Fatalf("printed a report before rejecting policy: %s", output.String())
	}
}

func TestCommandsRejectUnexpectedPositionalArguments(t *testing.T) {
	for _, command := range []string{"audit", "doctor", "serve"} {
		var output bytes.Buffer
		err := run([]string{command, "unexpected"}, &output, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "does not accept positional arguments") {
			t.Fatalf("%s accepted a stray argument: %v", command, err)
		}
		if output.Len() != 0 {
			t.Fatalf("%s printed output before rejecting a stray argument: %s", command, output.String())
		}
	}
}

func TestHelpRejectsUnknownCommand(t *testing.T) {
	var output bytes.Buffer
	if err := run([]string{"help", "unknown"}, &output, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown help command succeeded")
	}
	if output.Len() != 0 {
		t.Fatalf("unknown command printed general usage: %s", output.String())
	}
}

func TestHelpAndVersionRejectUnexpectedArguments(t *testing.T) {
	for _, arguments := range [][]string{
		{"--help", "unexpected"},
		{"-h", "unexpected"},
		{"help", "capture", "unexpected"},
		{"version", "unexpected"},
		{"--version", "unexpected"},
		{"-version", "unexpected"},
	} {
		var stdout, stderr bytes.Buffer
		if err := run(arguments, &stdout, &stderr); err == nil {
			t.Errorf("%v accepted an unexpected argument", arguments)
		}
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("%v wrote output before rejecting arguments: stdout=%q stderr=%q", arguments, stdout.String(), stderr.String())
		}
	}
}

func TestHelpAliasesPrintUsage(t *testing.T) {
	for _, arguments := range [][]string{{"--help"}, {"-h"}, {"help", "capture"}, {"capture", "--help"}} {
		var output bytes.Buffer
		if err := run(arguments, &output, &bytes.Buffer{}); err != nil {
			t.Fatalf("%v: %v", arguments, err)
		}
		if !strings.Contains(output.String(), "worldbisect capture") {
			t.Fatalf("%v did not print usage: %s", arguments, output.String())
		}
	}
}
