package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ClusterPilot-System/worldbisect/internal/api"
	"github.com/ClusterPilot-System/worldbisect/internal/artifact"
	"github.com/ClusterPilot-System/worldbisect/internal/auth"
	"github.com/ClusterPilot-System/worldbisect/internal/capture"
	"github.com/ClusterPilot-System/worldbisect/internal/config"
	"github.com/ClusterPilot-System/worldbisect/internal/experiment"
	"github.com/ClusterPilot-System/worldbisect/internal/model"
	"github.com/ClusterPilot-System/worldbisect/internal/oracle"
	"github.com/ClusterPilot-System/worldbisect/internal/report"
	"github.com/ClusterPilot-System/worldbisect/internal/runner"
	"github.com/ClusterPilot-System/worldbisect/internal/service"
	"github.com/ClusterPilot-System/worldbisect/internal/store"
	"github.com/ClusterPilot-System/worldbisect/internal/version"
)

const usageText = `WorldBisect - Git bisect for runtime reality

Usage:
  worldbisect capture [options] -- command [args...]
  worldbisect compare [options] -- command [args...]
  worldbisect explain [options] <analysis-id>
  worldbisect export [options] <entity-id>
  worldbisect handoff [options] --analysis <analysis-id>
  worldbisect import [options] <bundle.wcap>
  worldbisect verify [options] <certificate.json>
  worldbisect audit [options]
  worldbisect doctor [options]
  worldbisect serve [options]
  worldbisect version

Run "worldbisect help <command>" or "worldbisect --help" for more help.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stdout, usageText)
		return nil
	}
	if args[0] == "--help" || args[0] == "-h" {
		if len(args) != 1 {
			return errors.New("global help does not accept positional arguments")
		}
		fmt.Fprint(stdout, usageText)
		return nil
	}
	if len(args) > 1 && (args[1] == "--help" || args[1] == "-h" || args[1] == "-help") {
		return writeCommandHelp(args[0], stdout)
	}
	if args[0] == "help" {
		if len(args) > 2 {
			return errors.New("help accepts at most one command")
		}
		if len(args) == 1 {
			fmt.Fprint(stdout, usageText)
			return nil
		}
		return writeCommandHelp(args[1], stdout)
	}

	switch args[0] {
	case "capture":
		return runCapture(args[1:], stdout)
	case "compare":
		return runCompare(args[1:], stdout, stderr)
	case "explain":
		return runExplain(args[1:], stdout)
	case "export":
		return runExport(args[1:], stdout)
	case "handoff":
		return runHandoff(args[1:], stdout)
	case "import":
		return runImport(args[1:], stdout)
	case "verify":
		return runVerify(args[1:], stdout)
	case "audit":
		return runAudit(args[1:], stdout)
	case "doctor":
		return runDoctor(args[1:], stdout)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		if len(args) != 1 {
			return errors.New("version does not accept positional arguments")
		}
		fmt.Fprintln(stdout, version.String())
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func writeCommandHelp(command string, stdout io.Writer) error {
	switch command {
	case "capture":
		fmt.Fprintln(stdout, "Usage: worldbisect capture [options] -- command [args...]")
		fmt.Fprintln(stdout, "  --trace auto|on|off    native syscall tracing mode (default: auto)")
		fmt.Fprintln(stdout, "  --oracle exit=0        machine-checkable command oracle")
		fmt.Fprintln(stdout, "  --workspace PATH       workspace root (default: current directory)")
	case "compare":
		fmt.Fprintln(stdout, "Usage: worldbisect compare [options] -- command [args...]")
		fmt.Fprintln(stdout, "  --good ID --bad ID      capture IDs or bundles to compare")
		fmt.Fprintln(stdout, "  --format text|markdown|json|junit|sarif")
		fmt.Fprintln(stdout, "  --fail-on never|proven|supported|correlated|any")
	case "explain":
		fmt.Fprintln(stdout, "Usage: worldbisect explain [options] <analysis-id>")
		fmt.Fprintln(stdout, "  --format text|markdown|json|junit|sarif")
		fmt.Fprintln(stdout, "  --fail-on never|proven|supported|correlated|any")
	case "export":
		fmt.Fprintln(stdout, "Usage: worldbisect export --output PATH <entity-id>")
		fmt.Fprintln(stdout, "       worldbisect export --analysis ID [--preview | --output PATH --confirm]")
		fmt.Fprintln(stdout, "  --output PATH          required capture bundle output")
		fmt.Fprintln(stdout, "  --analysis ID          export a redacted diagnostic handoff instead")
		fmt.Fprintln(stdout, "  --preview              show redaction preview without writing a handoff")
		fmt.Fprintln(stdout, "  --confirm              confirm handoff after reviewing the preview")
	case "handoff":
		fmt.Fprintln(stdout, "Usage: worldbisect handoff [options] --analysis <analysis-id>")
		fmt.Fprintln(stdout, "  --preview              show redaction preview; --output may be omitted")
		fmt.Fprintln(stdout, "  --output PATH --confirm  write a reviewed diagnostic handoff")
	case "import":
		fmt.Fprintln(stdout, "Usage: worldbisect import [options] <bundle.wcap|bundle.wdiag>")
		fmt.Fprintln(stdout, "  --certificate-output PATH  save an imported diagnostic certificate")
	case "verify":
		fmt.Fprintln(stdout, "Usage: worldbisect verify [options] <certificate.json>")
		fmt.Fprintln(stdout, "  --public-key PATH      public key for certificate verification")
	case "audit":
		fmt.Fprintln(stdout, "Usage: worldbisect audit [options]")
		fmt.Fprintln(stdout, "  --store PATH           store directory to verify")
	case "doctor":
		fmt.Fprintln(stdout, "Usage: worldbisect doctor [options]")
		fmt.Fprintln(stdout, "  --store PATH           store directory to inspect")
	case "serve":
		fmt.Fprintln(stdout, "Usage: worldbisect serve [options]")
		fmt.Fprintln(stdout, "  --config PATH          configuration file")
		fmt.Fprintln(stdout, "  --listen ADDRESS       listen address override")
		fmt.Fprintln(stdout, "  --store PATH           store directory without --config")
	case "version":
		fmt.Fprintln(stdout, "Usage: worldbisect version")
	default:
		return fmt.Errorf("unknown command %q", command)
	}
	return nil
}

func defaultStore() string {
	if value := os.Getenv("WORLDBISECT_STORE"); value != "" {
		return value
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "worldbisect")
	}
	return ".worldbisect"
}

func splitCommand(args []string) ([]string, []string, error) {
	for index, argument := range args {
		if argument == "--" {
			if index == len(args)-1 {
				return nil, nil, errors.New("missing command after --")
			}
			return args[:index], args[index+1:], nil
		}
	}
	return nil, nil, errors.New("command separator -- is required")
}

func openStore(path string) (*store.Store, error) {
	return store.Open(path)
}

func runCapture(args []string, stdout io.Writer) error {
	flags, command, err := splitCommand(args)
	if err != nil {
		return err
	}
	set := flag.NewFlagSet("capture", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	workspace := set.String("workspace", "", "workspace root")
	label := set.String("label", "", "capture label")
	oracleSpec := set.String("oracle", "exit=0", "failure oracle")
	timeout := set.Duration("timeout", 2*time.Minute, "command timeout")
	maxWorkspaceFiles := set.Int("max-workspace-files", 10000, "maximum workspace files to scan")
	maxWorkspaceBytes := set.Int64("max-workspace-bytes", 1<<30, "maximum workspace bytes to scan")
	maxOutputBytes := set.Int64("max-output-bytes", 8<<20, "maximum captured stdout and stderr bytes")
	traceMode := set.String("trace", "auto", "native syscall tracing: auto, on, or off")
	output := set.String("output", "", "portable bundle output")
	format := set.String("format", "text", "text or json")
	if err := set.Parse(flags); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("capture does not accept positional arguments before --")
	}
	if *traceMode != "auto" && *traceMode != "on" && *traceMode != "off" {
		return fmt.Errorf("unsupported --trace value %q (use auto, on, or off)", *traceMode)
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("unsupported capture format %q (use text or json)", *format)
	}
	root, err := filepath.Abs(*workspace)
	if err != nil {
		return err
	}
	if *workspace == "" {
		root, err = os.Getwd()
		if err != nil {
			return err
		}
	}
	parsedOracle, err := oracle.Parse(*oracleSpec)
	if err != nil {
		return err
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	capturer := capture.New(dataStore, runner.New())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	record, err := capturer.Capture(ctx, capture.Request{
		Label:     *label,
		Workspace: root,
		Command: model.CommandSpec{
			Arguments:   command,
			Directory:   root,
			TimeoutMS:   timeout.Milliseconds(),
			Environment: model.EnvironmentFromList(os.Environ()),
		},
		Oracle:    parsedOracle,
		TraceMode: *traceMode,
		Limits:    model.CaptureLimits{MaxWorkspaceFiles: *maxWorkspaceFiles, MaxWorkspaceBytes: *maxWorkspaceBytes, MaxOutputBytes: *maxOutputBytes, Timeout: *timeout},
	})
	if record != nil && *output != "" {
		if err := artifact.ExportCapture(dataStore, record.ID, *output); err != nil {
			return err
		}
	}
	if record != nil {
		if *format == "json" {
			return writeJSON(stdout, record)
		}
		fmt.Fprint(stdout, report.Capture(record))
	}
	return err
}

func runCompare(args []string, stdout, stderr io.Writer) error {
	flags, command, err := splitCommand(args)
	if err != nil {
		return err
	}
	set := flag.NewFlagSet("compare", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	good := set.String("good", "", "good capture ID or bundle")
	bad := set.String("bad", "", "bad capture ID or bundle")
	repetitions := set.Int("repetitions", 3, "experiment repetitions")
	maxExperiments := set.Int("max-experiments", 128, "experiment budget")
	maxFactors := set.Int("max-factors", 512, "maximum supported factors")
	maxOutputBytes := set.Int64("max-output-bytes", 8<<20, "maximum captured stdout and stderr bytes per experiment")
	timeout := set.Duration("timeout", 0, "override command timeout")
	progress := set.Bool("progress", false, "write bounded experiment progress to stderr")
	format := set.String("format", "text", "text, json, junit, or sarif")
	certificate := set.String("certificate", "", "certificate output path")
	reportURL := set.String("report-url", "", "stable URL for the report")
	bundleURL := set.String("bundle-url", "", "stable URL for the diagnostic bundle")
	failOn := set.String("fail-on", "never", "exit 1 for never, proven, supported, correlated, or any")
	if err := set.Parse(flags); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("compare does not accept positional arguments before --")
	}
	if err := validateAnalysisOutput(*format, *failOn); err != nil {
		return err
	}
	if *good == "" || *bad == "" {
		return errors.New("--good and --bad are required")
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	goodID, err := resolveCapture(dataStore, *good)
	if err != nil {
		return err
	}
	badID, err := resolveCapture(dataStore, *bad)
	if err != nil {
		return err
	}
	goodCapture, err := dataStore.LoadCapture(goodID)
	if err != nil {
		return err
	}
	badCapture, err := dataStore.LoadCapture(badID)
	if err != nil {
		return err
	}
	if len(command) == 0 {
		command = append([]string(nil), badCapture.Command.Arguments...)
	}
	if *timeout > 0 {
		goodCapture.Command.TimeoutMS = timeout.Milliseconds()
		badCapture.Command.TimeoutMS = timeout.Milliseconds()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	engine := experiment.New(dataStore, runner.New())
	analysis, err := engine.Analyze(ctx, experiment.Request{
		Good:           goodCapture,
		Bad:            badCapture,
		Command:        command,
		Repetitions:    *repetitions,
		MaxExperiments: *maxExperiments,
		MaxFactors:     *maxFactors,
		MaxOutputBytes: *maxOutputBytes,
		Progress: func(event experiment.ProgressEvent) {
			if *progress {
				fmt.Fprintf(stderr, "progress: experiment=%s kind=%s cache_hit=%t\n", event.ExperimentID, event.Kind, event.CacheHit)
			}
		},
	})
	if analysis != nil && *certificate != "" {
		if err := artifact.WriteCertificate(dataStore, analysis.ID, *certificate); err != nil {
			return err
		}
	}
	if analysis != nil {
		outputErr := finishAnalysis(stdout, analysis, *format, report.OutputLinks{ReportURL: *reportURL, BundleURL: *bundleURL}, *failOn)
		if outputErr != nil {
			return outputErr
		}
		return err
	}
	return err
}

func resolveCapture(dataStore *store.Store, reference string) (string, error) {
	if strings.HasSuffix(reference, ".wcap") || strings.HasSuffix(reference, ".tar.gz") {
		return artifact.ImportBundle(dataStore, reference)
	}
	return reference, nil
}

func runExplain(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("explain", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	format := set.String("format", "text", "text, json, junit, or sarif")
	reportURL := set.String("report-url", "", "stable URL for the report")
	bundleURL := set.String("bundle-url", "", "stable URL for the diagnostic bundle")
	failOn := set.String("fail-on", "never", "exit 1 for never, proven, supported, correlated, or any")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return errors.New("analysis ID is required")
	}
	if err := validateAnalysisOutput(*format, *failOn); err != nil {
		return err
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	analysis, err := dataStore.LoadAnalysis(set.Arg(0))
	if err != nil {
		return err
	}
	return finishAnalysis(stdout, analysis, *format, report.OutputLinks{ReportURL: *reportURL, BundleURL: *bundleURL}, *failOn)
}

func validateAnalysisOutput(format, failOn string) error {
	switch format {
	case "text", "markdown", "json", "junit", "sarif":
	default:
		return fmt.Errorf("unsupported analysis format %q (use text, markdown, json, junit, or sarif)", format)
	}
	_, err := report.ShouldFail(model.StatusUnproven, failOn)
	return err
}

func finishAnalysis(stdout io.Writer, analysis *model.Analysis, format string, links report.OutputLinks, failOn string) error {
	if err := validateAnalysisOutput(format, failOn); err != nil {
		return err
	}
	fails, err := report.ShouldFail(analysis.Status, failOn)
	if err != nil {
		return err
	}
	if err := writeAnalysis(stdout, analysis, format, links); err != nil {
		return err
	}
	if fails {
		return fmt.Errorf("analysis status %s matched --fail-on %s", analysis.Status, failOn)
	}
	return nil
}

func writeAnalysis(stdout io.Writer, analysis *model.Analysis, format string, links report.OutputLinks) error {
	switch format {
	case "text", "markdown":
		_, err := fmt.Fprint(stdout, report.Markdown(analysis))
		return err
	case "json":
		encoded, err := report.JSON(analysis)
		if err != nil {
			return err
		}
		_, err = stdout.Write(encoded)
		return err
	case "junit":
		encoded, err := report.JUnit(analysis, links)
		if err != nil {
			return err
		}
		_, err = stdout.Write(encoded)
		return err
	case "sarif":
		encoded, err := report.SARIF(analysis, links)
		if err != nil {
			return err
		}
		_, err = stdout.Write(encoded)
		return err
	default:
		return fmt.Errorf("unsupported analysis format %q (use text, markdown, junit, or sarif)", format)
	}
}

func runExport(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("export", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	output := set.String("output", "", "output path")
	analysisID := set.String("analysis", "", "analysis ID for a redacted diagnostic bundle")
	preview := set.Bool("preview", false, "show redaction preview without exporting")
	confirm := set.Bool("confirm", false, "confirm creation of the diagnostic handoff")
	if err := set.Parse(args); err != nil {
		return err
	}
	if *output == "" && !(*analysisID != "" && *preview) {
		return errors.New("entity ID and --output are required")
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	if *analysisID != "" {
		if set.NArg() != 0 {
			return errors.New("do not provide an entity ID with --analysis")
		}
		return runDiagnosticHandoff(dataStore, *analysisID, *output, *preview, *confirm, stdout)
	}
	if set.NArg() != 1 {
		return errors.New("entity ID and --output are required")
	}
	if err := artifact.ExportCapture(dataStore, set.Arg(0), *output); err != nil {
		return err
	}
	fmt.Fprintln(stdout, *output)
	return nil
}

func runHandoff(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("handoff", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	output := set.String("output", "", "diagnostic bundle output path")
	analysisID := set.String("analysis", "", "analysis ID")
	preview := set.Bool("preview", false, "show redaction preview without exporting")
	confirm := set.Bool("confirm", false, "confirm creation of the diagnostic handoff")
	if err := set.Parse(args); err != nil {
		return err
	}
	if *analysisID == "" || (*output == "" && !*preview) {
		return errors.New("--analysis and --output are required (output may be omitted for --preview)")
	}
	if set.NArg() != 0 {
		return errors.New("handoff does not accept a positional entity ID")
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	return runDiagnosticHandoff(dataStore, *analysisID, *output, *preview, *confirm, stdout)
}

func runDiagnosticHandoff(dataStore *store.Store, analysisID, output string, preview, confirm bool, stdout io.Writer) error {
	previewResult, err := artifact.PreviewDiagnostic(dataStore, analysisID)
	if err != nil {
		return err
	}
	if preview {
		return writeJSON(stdout, previewResult)
	}
	if !confirm {
		return errors.New("diagnostic handoff requires explicit confirmation; run with --preview, review the redaction result, then repeat with --confirm")
	}
	if err := artifact.ExportDiagnostic(dataStore, analysisID, output); err != nil {
		return err
	}
	if err := dataStore.AppendAudit("support-handoff-export", "analysis", analysisID, map[string]any{
		"incident_id": previewResult.IncidentID,
	}); err != nil {
		return err
	}
	return writeJSON(stdout, struct {
		IncidentID string `json:"incident_id"`
		AnalysisID string `json:"analysis_id"`
		Output     string `json:"output"`
	}{IncidentID: previewResult.IncidentID, AnalysisID: analysisID, Output: output})
}

func runImport(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("import", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	certificateOutput := set.String("certificate-output", "", "write an imported diagnostic certificate")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return errors.New("bundle path is required")
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	if id, certificate, diagnosticErr := artifact.ImportDiagnostic(dataStore, set.Arg(0)); diagnosticErr == nil {
		if *certificateOutput != "" {
			if err := os.WriteFile(*certificateOutput, certificate, 0o644); err != nil {
				return err
			}
		}
		fmt.Fprintln(stdout, id)
		return nil
	} else if !errors.Is(diagnosticErr, artifact.ErrNotDiagnosticBundle) {
		return diagnosticErr
	}
	id, err := artifact.ImportBundle(dataStore, set.Arg(0))
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, id)
	return nil
}

func runVerify(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("verify", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	publicKey := set.String("public-key", "", "public key path")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return errors.New("certificate path is required")
	}
	result, err := artifact.VerifyCertificate(set.Arg(0), *publicKey)
	if err != nil {
		return err
	}
	if err := writeJSON(stdout, result); err != nil {
		return err
	}
	if !result.Valid {
		return errors.New("certificate verification failed")
	}
	return nil
}

func runAudit(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("audit", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("audit does not accept positional arguments")
	}
	dataStore, err := openStore(*storePath)
	if err != nil {
		return err
	}
	result, err := dataStore.VerifyAudit()
	if err != nil {
		return err
	}
	return writeJSON(stdout, result)
}

func runDoctor(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("doctor", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	storePath := set.String("store", defaultStore(), "store directory")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("doctor does not accept positional arguments")
	}
	checks := []map[string]any{
		{"name": "platform", "ok": runtime.GOOS == "linux", "value": runtime.GOOS + "/" + runtime.GOARCH},
		{"name": "procfs", "ok": exists("/proc/self/status")},
		{"name": "mountinfo", "ok": exists("/proc/self/mountinfo")},
		{"name": "store_parent", "ok": writableParent(*storePath), "value": *storePath},
		{"name": "native_trace", "ok": runtime.GOOS == "linux" && runtime.GOARCH == "amd64", "value": "linux/amd64 only in 1.0"},
	}
	if isWSL() {
		checks = append(checks, map[string]any{
			"name":  "native_trace_environment",
			"ok":    false,
			"value": "WSL detected; use a native Linux filesystem or --trace=off for /mnt workspaces",
		})
	}
	return writeJSON(stdout, map[string]any{"version": version.String(), "checks": checks})
}

func isWSL() bool {
	for _, path := range []string{"/proc/version", "/proc/sys/kernel/osrelease"} {
		content, err := os.ReadFile(path)
		if err == nil {
			value := strings.ToLower(string(content))
			if strings.Contains(value, "microsoft") || strings.Contains(value, "wsl") {
				return true
			}
		}
	}
	return false
}

func runServe(args []string, stdout, stderr io.Writer) error {
	set := flag.NewFlagSet("serve", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	configPath := set.String("config", "", "configuration file")
	listen := set.String("listen", "", "listen address override")
	storePath := set.String("store", defaultStore(), "store directory")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("serve does not accept positional arguments")
	}
	cfg := config.Default()
	if *configPath != "" {
		loaded, err := config.Load(*configPath)
		if err != nil {
			return err
		}
		cfg = loaded
	} else {
		cfg.DataDir = *storePath
		if raw := os.Getenv("WORLDBISECT_TOKEN"); raw != "" {
			hash := auth.HashToken(raw)
			cfg.Tokens = []config.Token{{Name: "environment", Hash: hash, Scopes: []string{"read", "capture:write", "analysis:write"}}}
		}
	}
	if *listen != "" {
		cfg.Listen = *listen
	}
	dataStore, err := openStore(cfg.DataDir)
	if err != nil {
		return err
	}
	runtimeService := service.New(cfg, dataStore, runner.New())
	server := api.New(cfg, dataStore, runtimeService)
	httpServer := &http.Server{
		Addr:              cfg.Listen,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runtimeService.Run(ctx)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()
	fmt.Fprintln(stdout, "WorldBisect listening on", cfg.Listen)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func writeJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writableParent(path string) bool {
	parent := filepath.Dir(path)
	for {
		info, err := os.Stat(parent)
		if err == nil && info.IsDir() {
			file, err := os.CreateTemp(parent, ".worldbisect-doctor-")
			if err != nil {
				return false
			}
			name := file.Name()
			_ = file.Close()
			_ = os.Remove(name)
			return true
		}
		next := filepath.Dir(parent)
		if next == parent {
			return false
		}
		parent = next
	}
}

func parseDurationSeconds(value string) (int64, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	seconds := int64(duration / time.Second)
	if seconds <= 0 {
		return 0, errors.New("duration must be positive")
	}
	return seconds, nil
}

func requestJSON(client *http.Client, method, url, token, idempotency string, body any, output any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, url, reader)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	if idempotency != "" {
		request.Header.Set("Idempotency-Key", idempotency)
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(payload)))
	}
	if output == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(output)
}

func integerEnv(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
