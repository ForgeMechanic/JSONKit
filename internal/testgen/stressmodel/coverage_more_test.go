package stressmodel

import (
	"bytes"
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
)

func TestFixturesHelperBranches(t *testing.T) {
	if _, err := profileOrError("unknown"); err == nil {
		t.Fatalf("expected unknown profile error")
	}
	if _, err := profileOrError("jsonc"); err != nil {
		t.Fatalf("expected jsonc profile lookup to succeed: %v", err)
	}
	if _, err := profileOrError("json5"); err != nil {
		t.Fatalf("expected json5 profile lookup to succeed: %v", err)
	}

	if got := renderJSON5Variant([]byte(`{"a":1,}`), 1, TierSmall); !bytes.Contains(got, []byte(`,}`)) {
		t.Fatalf("existing trailing comma should be preserved: %q", string(got))
	}
	if got := renderJSON5Variant([]byte(`[1,2]`), 1, TierSmall); !bytes.Contains(got, []byte(`[1,2]`)) {
		t.Fatalf("non-object payload should remain intact: %q", string(got))
	}

	path := filepath.Join(t.TempDir(), "crlf.json")
	if err := writeFile(path, []byte("a\r\nb\r\n")); err != nil {
		t.Fatalf("writeFile failed: %v", err)
	}
}

func TestStressFaultHelpersAndRandomSelection(t *testing.T) {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		t.Fatalf("missing strict profile")
	}
	rng := rand.New(rand.NewSource(7))

	// Covers randomFaultKind and random-plan application path.
	applied, out := applyFaultPlan([]byte(`{"a":"x","b":1}`), FaultPlan{RandomCount: 2}, rng, p)
	if len(applied) != 2 {
		t.Fatalf("expected two random faults, got %d", len(applied))
	}
	if len(out) == 0 {
		t.Fatalf("fault output should not be empty")
	}

	_, info := applyOneFault([]byte(`{"a":1}`), FaultSpec{Kind: FaultKind("invalid"), Occurrence: 0}, rng, p)
	if info.Applied {
		t.Fatalf("unsupported fault should not be marked applied")
	}
	if info.Detail == "" {
		t.Fatalf("unsupported fault should include detail")
	}

	toks := []lex.Token{{Kind: lex.KindString}, {Kind: lex.KindNumber}}
	if _, ok := pickToken(toks, lex.KindTrue, 0, rng); ok {
		t.Fatalf("pickToken should miss absent kinds")
	}
	if _, ok := pickToken(toks, lex.KindString, 3, rng); ok {
		t.Fatalf("pickToken should fail out-of-range occurrence")
	}
	if _, ok := pickToken(toks, lex.KindString, -1, rand.New(rand.NewSource(0))); !ok {
		t.Fatalf("pickToken random selection should succeed")
	}

	if got := string(insertAt([]byte("ab"), 1, []byte("X"))); got != "aXb" {
		t.Fatalf("insertAt mismatch: %q", got)
	}
	if got := max(2, 5); got != 5 {
		t.Fatalf("max should return larger value, got %d", got)
	}
}
