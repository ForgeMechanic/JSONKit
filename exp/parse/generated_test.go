package parse

import (
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/print"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/internal/testgen"
)

func mustProfileGenerated(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func TestParseGeneratedLargeStrictLossless(t *testing.T) {
	p := testgen.DefaultParams(404, mustProfileGenerated(t, profile.ProfileStrict))
	p.Shape = testgen.ShapeObjectHeavy
	p.MaxDepth = 10
	p.AvgBranching = 5
	p.MaxBranching = 7
	p.TargetNodes = 5000
	p.EmitWhitespace = true
	p.EmitComments = false
	p.EmitTrailingCommas = false

	a, err := testgen.Generate(p)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if a.Metadata.Summary.TotalNodes < 500 {
		t.Fatalf("expected large generated tree, got nodes=%d", a.Metadata.Summary.TotalNodes)
	}

	src := source.NewBytes("large.json", a.Text)
	r := Parse(src, p.Profile)
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics for generated strict input, got %d", len(r.Diagnostics))
	}
	if r.Tree.Root() == cst.NoNode {
		t.Fatalf("expected root node")
	}

	out, err := print.LosslessBytes(src, r.Tree)
	if err != nil {
		t.Fatalf("LosslessBytes error: %v", err)
	}
	if !reflect.DeepEqual(out, a.Text) {
		t.Fatalf("lossless printer mismatch on generated large input")
	}
}

func TestParseGeneratedFaultRecoverySingleAndMulti(t *testing.T) {
	tests := []struct {
		name string
		plan testgen.FaultPlan
		seed int64
	}{
		{
			name: "single fault",
			seed: 8001,
			plan: testgen.FaultPlan{
				Faults: []testgen.FaultSpec{
					{Kind: testgen.FaultInvalidToken, Occurrence: 0},
				},
			},
		},
		{
			name: "multi fault",
			seed: 8002,
			plan: testgen.FaultPlan{
				Faults: []testgen.FaultSpec{
					{Kind: testgen.FaultMissingComma, Occurrence: 0},
					{Kind: testgen.FaultMalformedNumber, Occurrence: 0},
					{Kind: testgen.FaultInvalidToken, Occurrence: 0},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := testgen.DefaultParams(tt.seed, mustProfileGenerated(t, profile.ProfileStrict))
			p.Shape = testgen.ShapeArrayHeavy
			p.TargetNodes = 700
			p.AvgBranching = 4
			p.MaxBranching = 5
			p.FaultPlan = tt.plan

			a, err := testgen.Generate(p)
			if err != nil {
				t.Fatalf("Generate error: %v", err)
			}
			applied := 0
			for _, f := range a.Metadata.Faults {
				if f.Applied {
					applied++
				}
			}
			if applied == 0 {
				t.Fatalf("expected at least one applied fault")
			}

			r := Parse(source.NewBytes("faulted.json", a.Text), p.Profile)
			if len(r.Diagnostics) == 0 {
				t.Fatalf("expected diagnostics for faulted generated input")
			}
			if r.Tree.Root() == cst.NoNode {
				t.Fatalf("expected partial CST root")
			}
			if r.Tree.Tokens()[len(r.Tree.Tokens())-1].Kind != lex.KindEOF {
				t.Fatalf("expected EOF token at end")
			}
		})
	}
}
