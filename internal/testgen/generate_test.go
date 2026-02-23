package testgen

import (
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func TestGenerateDeterministic(t *testing.T) {
	p := DefaultParams(12345, mustProfile(t, profile.ProfileStrict))
	p.Shape = ShapeMixed
	p.TargetNodes = 300

	a1, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	a2, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	if !reflect.DeepEqual(a1, a2) {
		t.Fatalf("generated artifact must be deterministic for same seed+params")
	}
}

func TestGenerateStrictProfileAlignment(t *testing.T) {
	p := DefaultParams(7, mustProfile(t, profile.ProfileStrict))
	p.TargetNodes = 220
	p.EmitComments = true
	p.EmitTrailingCommas = true

	a, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	lr := lex.Scan(source.NewBytes("strict.json", a.Text), p.Profile)
	for _, tok := range lr.All {
		if tok.Kind == lex.KindLineComment || tok.Kind == lex.KindBlockComment {
			t.Fatalf("strict profile generator must not emit comments")
		}
		if tok.Kind == lex.KindIdentifier {
			t.Fatalf("strict profile generator must not emit unquoted identifiers")
		}
	}
	for _, d := range lr.Diagnostics {
		if d.Code == lex.DiagSingleQuoteDisabled ||
			d.Code == lex.DiagCommentDisabled ||
			d.Code == lex.DiagUnquotedKeyDisabled {
			t.Fatalf("generator emitted feature outside strict profile: %s", d.Code)
		}
	}
}

func TestGenerateFaultPlanRecovery(t *testing.T) {
	p := DefaultParams(2026, mustProfile(t, profile.ProfileStrict))
	p.Shape = ShapeArrayHeavy
	p.TargetNodes = 260
	p.AvgBranching = 4
	p.MaxBranching = 5
	p.FaultPlan = FaultPlan{
		Faults: []FaultSpec{
			{Kind: FaultMissingComma, Occurrence: 0},
			{Kind: FaultInvalidToken, Occurrence: 0},
		},
	}

	a, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if len(a.Metadata.Faults) != 2 {
		t.Fatalf("expected 2 fault metadata entries, got %d", len(a.Metadata.Faults))
	}
	for i, f := range a.Metadata.Faults {
		if !f.Applied {
			t.Fatalf("fault %d not applied: %+v", i, f)
		}
	}

	pr := parse.Parse(source.NewBytes("fault.json", a.Text), p.Profile)
	if len(pr.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics for faulted input")
	}
	if pr.Tree.Root() == cst.NoNode {
		t.Fatalf("expected partial CST root for faulted input")
	}
}

func TestGenerateRandomFaultsDeterministic(t *testing.T) {
	p := DefaultParams(8080, mustProfile(t, profile.ProfileJSONC))
	p.TargetNodes = 220
	p.EmitComments = true
	p.FaultPlan = FaultPlan{
		RandomCount: 3,
	}

	a1, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	a2, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	if !reflect.DeepEqual(a1.Metadata.Faults, a2.Metadata.Faults) {
		t.Fatalf("random fault selection must be deterministic by seed")
	}
}
