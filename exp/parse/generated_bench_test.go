package parse

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/internal/testgen"
)

func mustProfileBench(id profile.ProfileID) profile.Profile {
	p, ok := profile.Lookup(id)
	if !ok {
		panic("missing profile: " + string(id))
	}
	return p
}

func BenchmarkParseGeneratedLargeValid(b *testing.B) {
	p := testgen.DefaultParams(9001, mustProfileBench(profile.ProfileStrict))
	p.Shape = testgen.ShapeMixed
	p.TargetNodes = 4000
	p.EmitWhitespace = true
	p.EmitComments = false
	p.EmitTrailingCommas = false

	a, err := testgen.Generate(p)
	if err != nil {
		b.Fatalf("Generate error: %v", err)
	}
	src := source.NewBytes("bench-valid.json", a.Text)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Parse(src, p.Profile)
	}
}

func BenchmarkParseGeneratedLargeInvalid(b *testing.B) {
	p := testgen.DefaultParams(9002, mustProfileBench(profile.ProfileStrict))
	p.Shape = testgen.ShapeArrayHeavy
	p.TargetNodes = 4000
	p.AvgBranching = 5
	p.MaxBranching = 6
	p.FaultPlan = testgen.FaultPlan{
		Faults: []testgen.FaultSpec{
			{Kind: testgen.FaultMissingComma, Occurrence: 0},
			{Kind: testgen.FaultMalformedNumber, Occurrence: 0},
			{Kind: testgen.FaultInvalidToken, Occurrence: 0},
		},
	}

	a, err := testgen.Generate(p)
	if err != nil {
		b.Fatalf("Generate error: %v", err)
	}
	src := source.NewBytes("bench-invalid.json", a.Text)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Parse(src, p.Profile)
	}
}
