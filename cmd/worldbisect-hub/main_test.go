package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitializeAndListenGuard(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"init", "--config", filepath.Join(t.TempDir(), "hub.json")}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Read token: wbh_") || !strings.Contains(output.String(), "Write token: wbh_") {
		t.Fatal("missing one-time token output")
	}
	for _, address := range []string{"0.0.0.0:8090", ":8090", "example.com:8090", "[::]:8090"} {
		if err := validateListen(address, false); err == nil {
			t.Errorf("unguarded remote address: %s", address)
		}
	}
	for _, address := range []string{"127.0.0.1:8090", "[::1]:8090"} {
		if err := validateListen(address, false); err != nil {
			t.Error(err)
		}
	}
	if err := validateListen("0.0.0.0:8090", true); err != nil {
		t.Error(err)
	}
}

func TestSubcommandHelpExitsSuccessfully(t *testing.T) {
	for _, command := range []string{"init", "credential", "audit-verify", "serve"} {
		for _, help := range []string{"-h", "--help"} {
			t.Run(command+"/"+help, func(t *testing.T) {
				var output, errors bytes.Buffer
				if err := run(context.Background(), []string{command, help}, &output, &errors); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(errors.String(), "Usage of "+command+":") {
					t.Fatalf("missing subcommand help: %q", errors.String())
				}
				if output.Len() != 0 {
					t.Fatalf("unexpected command output: %q", output.String())
				}
			})
		}
	}
}

func TestSubcommandHelpRejectsTrailingArguments(t *testing.T) {
	for _, command := range []string{"init", "credential", "audit-verify", "serve"} {
		for _, help := range []string{"-h", "--help"} {
			t.Run(command+"/"+help, func(t *testing.T) {
				var output, errors bytes.Buffer
				err := run(context.Background(), []string{command, help, "unexpected"}, &output, &errors)
				if err == nil || !strings.Contains(err.Error(), "unexpected "+command+" help arguments") {
					t.Fatalf("expected trailing help argument error, got %v", err)
				}
				if output.Len() != 0 {
					t.Fatalf("unexpected command output: %q", output.String())
				}
			})
		}
	}
}

func TestSubcommandInvalidFlagStillFails(t *testing.T) {
	var output, errors bytes.Buffer
	if err := run(context.Background(), []string{"serve", "--unknown"}, &output, &errors); err == nil {
		t.Fatal("invalid flag unexpectedly succeeded")
	}
}

func TestGlobalHelpRejectsUnexpectedArguments(t *testing.T) {
	for _, help := range []string{"-h", "--help"} {
		t.Run(help, func(t *testing.T) {
			var output, errors bytes.Buffer
			err := run(context.Background(), []string{help, "unexpected"}, &output, &errors)
			if err == nil || !strings.Contains(err.Error(), "unexpected help arguments") {
				t.Fatalf("expected help argument error, got %v", err)
			}
			if output.Len() != 0 || errors.Len() != 0 {
				t.Fatalf("unexpected output before validation: stdout=%q stderr=%q", output.String(), errors.String())
			}
		})
	}
}
