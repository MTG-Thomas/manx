// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Drive the shipped menu, relocating its output and faking every operator
// interaction and action. The second menu prompt quits after one selection.
func TestRescueMenu(t *testing.T) {
	script, err := os.ReadFile("../../manx-iso/toolkit-overlay/bin/rescue-menu.sh")
	if err != nil {
		t.Fatal(err)
	}
	menu := strings.Replace(string(script), "OUT=/toolkit/out;", "OUT=./out;", 1)
	if menu == string(script) {
		t.Fatal("could not isolate menu output")
	}
	const (
		status  = "--check-danger status\nrun status\n"
		refusal = "--check-danger img-out\nconfirm\n"
	)
	for _, tc := range []struct {
		name, selection, metadata string
		failures                  []string
		wantRC                    int
		calls                     string
		diagnostics               []string
	}{
		{"safe", "status", "safe", nil, 0, status, nil},
		{"lookup error", "status", "safe", []string{"LOOKUP=9"}, 9, "--check-danger status\n", []string{"lookup failed", "rc=9"}},
		{"unregistered", "status-tail", "", []string{"LOOKUP=2"}, 2, "--check-danger audit\n", []string{"lookup failed"}},
		{"empty", "status", "", nil, 2, "--check-danger status\n", []string{"Invalid danger"}},
		{"invalid", "status", "safe\ndanger", nil, 2, "--check-danger status\n", []string{"Invalid danger"}},
		{"refused", "img-out", "danger", []string{"CONFIRM=1"}, 1, refusal, nil},
		{"cancelled", "img-out", "danger", []string{"CONFIRM=255"}, 255, refusal, nil},
		{"confirmed", "bringup-vm", "danger", nil, 0, "--check-danger bringup-windows-vm\nconfirm\nrun bringup-windows-vm --i-know\n", nil},
		{"session", "session", "safe", nil, 0, "--check-danger session\nrun session status\n", nil},
		{"action failure", "status", "safe", []string{"ACTION=23"}, 23, status, []string{"rc=23"}},
		{"log failure", "status", "safe", []string{"LOG=74"}, 74, status, []string{"log failed", "rc=74"}},
		{"both fail", "status", "safe", []string{"ACTION=23", "LOG=74"}, 23, status, []string{"rc=23", "log failed", "rc=74"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := func(name, body string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nset -eu\n"+body), 0700); err != nil {
					t.Fatal(err)
				}
			}
			fake("df", "exit 0")
			fake("whiptail", `case "$2" in
  "MANX rescue menu")
    [ ! -e selected ] || exit 1
    : >selected
    echo "$SELECT" >&2 ;;
  "Recovery session") echo status >&2 ;;
  destructive:*)
    [ "$3" = --defaultno ] && [ "$4" = --yesno ] || exit 82
    echo confirm >>calls; exit "$CONFIRM" ;;
  *) exit 5 ;;
esac`)
			fake("manx", `if [ "$1" = --check-danger ]; then
  echo "$*" >>calls
  printf '%s\n' "$METADATA"
  if [ "$LOOKUP" != 0 ]; then echo "lookup failed" >&2; fi
  exit "$LOOKUP"
fi
echo "run $*" >>calls
echo output
echo diagnostic >&2
exit "$ACTION"`)
			fake("tee", `[ "$1" = -a ] && [ "$2" = ./out/last-run.log ] || exit 81
cat >stream
cat stream
if [ "$LOG" != 0 ]; then echo "log failed" >&2; exit "$LOG"; fi
cat stream >>"$2"`)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "/bin/sh", "-c", menu)
			cmd.Dir = dir
			cmd.Env = append([]string{
				"PATH=" + dir + ":/usr/bin:/bin", "SELECT=" + tc.selection, "METADATA=" + tc.metadata,
				"LOOKUP=0", "CONFIRM=0", "ACTION=0", "LOG=0",
			}, tc.failures...)
			output, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.wantRC {
				t.Fatalf("wanted exit %d, got %v\n%s", tc.wantRC, err, output)
			}
			for _, diagnostic := range tc.diagnostics {
				if !strings.Contains(string(output), diagnostic) {
					t.Errorf("missing %q in %q", diagnostic, output)
				}
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil || string(calls) != tc.calls {
				t.Fatalf("calls = %q, %v; want %q", calls, err, tc.calls)
			}
			if strings.Contains(tc.calls, "\nrun ") {
				const lines = "output\ndiagnostic\n"
				if !strings.Contains(string(output), lines) {
					t.Errorf("action output missing from %q", output)
				}
				if !slices.Contains(tc.failures, "LOG=74") {
					log, err := os.ReadFile(filepath.Join(dir, "out/last-run.log"))
					if err != nil || string(log) != lines {
						t.Errorf("log = %q, %v", log, err)
					}
				}
			}
		})
	}
}
