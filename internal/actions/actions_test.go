// Package actions - internal test for parity + audit contract.
// SPDX-License-Identifier: AGPL-3.0-or-later
package actions

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MTG-Thomas/manx/internal/audit"
)

// The parity lists live in parity.go (single source; shared with non-test code).
// (SPEC_VERBS / SPEC_DESTRUCTIVE defined there.)

func TestParity(t *testing.T) {
	r := Default()
	got := []string{}
	for _, a := range r.List() {
		got = append(got, a.Verb)
	}
	if strings.Join(got, ",") != strings.Join(SPEC_VERBS, ",") {
		t.Fatalf("registry verbs %v differ from spec %v", got, SPEC_VERBS)
	}
	for _, verb := range SPEC_VERBS {
		a, ok := r.Get(verb)
		if !ok {
			t.Fatalf("verb %s missing from registry", verb)
		}
		if a.Runs == nil {
			t.Fatalf("verb %s has no action body", verb)
		}
		if a.Danger != SPEC_DESTRUCTIVE[verb] {
			t.Fatalf("verb %s: registered Danger=%v, spec says %v", verb, a.Danger, SPEC_DESTRUCTIVE[verb])
		}
	}
}

// Exercise the shared runner with registry metadata but never execute a rescue
// action, even after a placeholder gains a real implementation.
func TestGate(t *testing.T) {
	for _, action := range Default().List() {
		for _, view := range []string{"cli", "menu", "tui", "harness"} {
			t.Run(action.Verb+"/"+view, func(t *testing.T) {
				testGate(t, action, view)
			})
		}
	}
}

func testGate(t *testing.T, action Action, view string) {
	var calls int
	var bodyErr error
	// Keep the full registry so a lookup can select the wrong metadata or handler.
	reg := &Registry{}
	for _, entry := range Default().List() {
		verb := entry.Verb
		entry.Runs = func([]string) error {
			if verb != action.Verb {
				t.Fatalf("dispatched %q, want %q", verb, action.Verb)
			}
			calls++
			return bodyErr
		}
		if err := reg.Add(entry); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(t.TempDir(), "audit.log")
	gate := reg.NewAuditor(path)
	var previous []byte
	check := func(args []string, wantErr error, wantCalls int, danger, result string) {
		t.Helper()
		calls = 0
		var err error
		if view == "cli" {
			err = gate.Run(action.Verb, args)
		} else {
			err = gate.RunView(view, action.Verb, args)
		}
		if !errors.Is(err, wantErr) || calls != wantCalls {
			t.Fatalf("args %q: got error %v and %d calls, want %v and %d calls", args, err, calls, wantErr, wantCalls)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		line, ok := bytes.CutPrefix(data, previous)
		if !ok || bytes.Count(line, []byte("\n")) != 1 || !bytes.HasSuffix(line, []byte("\n")) {
			t.Fatalf("args %q: expected exactly one appended audit line, before %q, after %q", args, previous, data)
		}
		var row audit.Row
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		if row.Verb != action.Verb || row.View != view || row.Danger != danger || row.Result != result {
			t.Fatalf("args %q: got %+v, want verb=%q view=%q danger=%q result=%q", args, row, action.Verb, view, danger, result)
		}
		previous = data
	}

	var args []string
	danger := ""
	if action.Danger {
		check(nil, ErrGateRefused, 0, "denied", "error:refused")
		check([]string{"--i-know=false"}, ErrGateRefused, 0, "denied", "error:refused")
		args = []string{"--i-know"}
		danger = "i-know"
	}
	check(args, nil, 1, danger, "ok")
	bodyErr = errors.New("fixture failure")
	check(args, bodyErr, 1, danger, "error:fixture failure")
}

func TestRegistryNotEmpty(t *testing.T) {
	r := Default()
	if len(r.List()) == 0 {
		t.Fatal("registry empty: parity contract violation")
	}
}
