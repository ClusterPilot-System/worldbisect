#!/usr/bin/env bash
set -Eeuo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

grep -q '^  comment-pr:' action.yml
grep -q '^  github-token:' action.yml
grep -q "default: '1.2.1'" action.yml
grep -q '1.2.1/amd64' scripts/github-install.sh
grep -q '1.2.1/arm64' scripts/github-install.sh
grep -q 'Publish JUnit test check' actions/compare/action.yml
grep -q 'Prepare SARIF for Code Scanning' actions/compare/action.yml
grep -q 'Update pull request summary comment' actions/compare/action.yml

python3 -m unittest discover -s scripts -p 'test_action_mode.py'

binary="$tmp/worldbisect"
# The race build deliberately disables the native ptrace tracer. This keeps the
# local WSL harness deterministic; GitHub-hosted Linux runners exercise native
# tracing through the existing end-to-end and release checks.
go build -race -o "$binary" ./cmd/worldbisect

mkdir -p "$tmp/good" "$tmp/bad"
printf 'mode=good\n' > "$tmp/good/config.txt"
printf 'mode=bad\n' > "$tmp/bad/config.txt"
cat > "$tmp/check.go" <<'EOF'
package main

import (
	"os"
	"strings"
)

func main() {
	if os.Getenv("EXPECT_ARG") == "1" && (len(os.Args) != 2 || os.Args[1] != "--check-argument") {
		os.Exit(2)
	}
	content, err := os.ReadFile("config.txt")
	if err != nil || strings.TrimSpace(string(content)) != "mode=good" {
		os.Exit(1)
	}
}
EOF
GO111MODULE=off go build -o "$tmp/check" "$tmp/check.go"

run_action() {
  local fail_policy=$1 output_dir=$2
  mkdir -p "$output_dir"
  local sha256=${INPUT_SHA256_TEST:-0000000000000000000000000000000000000000000000000000000000000000}
  GITHUB_WORKSPACE="$tmp" \
  GITHUB_OUTPUT="$output_dir/outputs" \
  WORLD_BISECT_OUTPUT_DIR="$output_dir" \
  WORLDBISECT_BINARY="$binary" \
  INPUT_COMMAND="${INPUT_COMMAND_TEST:-$tmp/check}" \
  INPUT_GOOD_WORKSPACE=good \
  INPUT_BAD_WORKSPACE=bad \
  INPUT_SHA256="$sha256" \
  INPUT_ORACLE=exit=0 \
  INPUT_REPETITIONS=1 \
  INPUT_MAX_EXPERIMENTS=8 \
  INPUT_FAIL_ON="$fail_policy" \
  bash scripts/github-action.sh
}

INPUT_SHA256_TEST='' run_action never "$tmp/no-sha256"
grep -q '^status=PROVEN$' "$tmp/no-sha256/outputs"
grep -q "^junit-path=$tmp/no-sha256/artifacts/report.junit.xml$" "$tmp/no-sha256/outputs"
grep -q "^sarif-path=$tmp/no-sha256/artifacts/report.sarif$" "$tmp/no-sha256/outputs"

EXPECT_ARG=1 INPUT_COMMAND_TEST="$tmp/check"$'\n  --check-argument' run_action never "$tmp/multiline-command"
grep -q '^status=PROVEN$' "$tmp/multiline-command/outputs"

run_action never "$tmp/pass"
test -s "$tmp/pass/artifacts/report.md"
test -s "$tmp/pass/artifacts/report.json"
test -s "$tmp/pass/artifacts/report.junit.xml"
test -s "$tmp/pass/artifacts/report.sarif"
test -s "$tmp/pass/artifacts/handoff-preview.json"
test -s "$tmp/pass/artifacts/diagnosis.wdiag"
test -s "$tmp/pass/artifacts/result.wbc"
grep -q '^status=PROVEN$' "$tmp/pass/outputs"
grep -q "^junit-path=$tmp/pass/artifacts/report.junit.xml$" "$tmp/pass/outputs"
grep -q "^sarif-path=$tmp/pass/artifacts/report.sarif$" "$tmp/pass/outputs"
grep -qx '0' "$tmp/pass/exit-code"

run_action proven "$tmp/fail"
test -s "$tmp/fail/artifacts/report.md"
grep -qx '1' "$tmp/fail/exit-code"
if grep -R -E 'TOKEN|kubeconfig|mode=bad' "$tmp/fail/artifacts"; then
  echo 'action artifacts contain unsafe fixture material' >&2
  exit 1
fi

printf 'github action test: PASS\n'
