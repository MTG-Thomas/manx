// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"bytes"
	"testing"

	"github.com/MTG-Thomas/manx/internal/actions"
)

func TestCheckDanger(t *testing.T) {
	reg := &actions.Registry{}
	for _, a := range actions.Default().List() {
		a.Runs = func([]string) error {
			t.Fatalf("metadata query ran %q", a.Verb)
			return nil
		}
		if err := reg.Add(a); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		want := "safe\n"
		if a.Danger {
			want = "danger\n"
		}
		if err := checkDanger(reg, []string{a.Verb}, &out); err != nil || out.String() != want {
			t.Errorf("%s: got %q, %v; want %q", a.Verb, out.String(), err, want)
		}
	}
	for _, args := range [][]string{nil, {""}, {"unknown"}, {"img-out", "--i-know"}} {
		var out bytes.Buffer
		if err := checkDanger(reg, args, &out); err == nil || out.Len() != 0 {
			t.Errorf("invalid lookup %q: got %q, %v", args, out.String(), err)
		}
	}
}
