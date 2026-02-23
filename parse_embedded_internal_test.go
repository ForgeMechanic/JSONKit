package jsonkit

import (
	"testing"

	expparse "github.com/forgemechanic/jsonkit/exp/parse"
)

func TestMapEmbeddedBlockClonesAndHookMapping(t *testing.T) {
	terms := [][]byte{[]byte("END")}
	codes := []string{"ORIG"}
	hookCalled := false

	in := EmbeddedBlock{
		Start:          3,
		End:            9,
		Terminators:    terms,
		UseHostOffsets: true,
		HookCodes:      codes,
		DiagnosticHook: func(ctx DiagnosticContext) DiagnosticDecision {
			hookCalled = true
			if ctx.Index != 2 || ctx.Depth != 1 || ctx.RecoveryEvents != 4 {
				t.Fatalf("unexpected hook context: %+v", ctx)
			}
			repl := ctx.Diagnostic
			repl.Message = "replaced"
			return DiagnosticDecision{
				Suppress:         true,
				Replace:          &repl,
				EndEmbeddedBlock: true,
			}
		},
	}

	out := mapEmbeddedBlock(in)
	if out == nil {
		t.Fatalf("expected mapped embedded block")
	}
	if out.Start != 3 || out.End != 9 || !out.UseHostOffsets {
		t.Fatalf("unexpected mapped scalar fields: %+v", out)
	}

	terms[0][0] = 'X'
	codes[0] = "MUTATED"
	if string(out.Terminators[0]) != "END" {
		t.Fatalf("expected terminator deep copy, got %q", string(out.Terminators[0]))
	}
	if out.HookCodes[0] != "ORIG" {
		t.Fatalf("expected hook code copy, got %q", out.HookCodes[0])
	}

	decision := out.DiagnosticHook(expparse.EmbeddedDiagnosticContext{
		Diagnostic:     Diagnostic{Code: "D1", Message: "original"},
		Index:          2,
		Depth:          1,
		RecoveryEvents: 4,
	})
	if !hookCalled {
		t.Fatalf("expected mapped hook to invoke source hook")
	}
	if !decision.Suppress || !decision.EndBlock {
		t.Fatalf("unexpected mapped hook decision: %+v", decision)
	}
	if decision.Replace == nil || decision.Replace.Message != "replaced" {
		t.Fatalf("unexpected mapped replacement diagnostic: %+v", decision.Replace)
	}
}

func TestCloneTerminatorListNilAndDeepCopy(t *testing.T) {
	if out := cloneTerminatorList(nil); out != nil {
		t.Fatalf("expected nil input to remain nil")
	}
	if out := cloneTerminatorList([][]byte{}); out != nil {
		t.Fatalf("expected empty input to normalize to nil")
	}

	in := [][]byte{[]byte("a"), []byte("bc")}
	out := cloneTerminatorList(in)
	if len(out) != 2 || string(out[0]) != "a" || string(out[1]) != "bc" {
		t.Fatalf("unexpected clone output: %+v", out)
	}
	in[1][0] = 'X'
	if string(out[1]) != "bc" {
		t.Fatalf("expected deep copy of terminators, got %q", string(out[1]))
	}
}
