package jsonkit

import "testing"

func TestCloneEmbeddedBlockDeepCopy(t *testing.T) {
	in := EmbeddedBlock{
		Start:       1,
		End:         9,
		Terminators: [][]byte{[]byte("END")},
		HookCodes:   []string{"A"},
	}
	out := cloneEmbeddedBlock(in)

	if out.Start != in.Start || out.End != in.End {
		t.Fatalf("scalar fields not preserved")
	}
	if len(out.Terminators) != 1 || string(out.Terminators[0]) != "END" {
		t.Fatalf("unexpected cloned terminators: %+v", out.Terminators)
	}
	if len(out.HookCodes) != 1 || out.HookCodes[0] != "A" {
		t.Fatalf("unexpected cloned hook codes: %+v", out.HookCodes)
	}

	in.Terminators[0][0] = 'X'
	in.HookCodes[0] = "B"
	if string(out.Terminators[0]) != "END" {
		t.Fatalf("terminator was not deep-copied")
	}
	if out.HookCodes[0] != "A" {
		t.Fatalf("hook codes were not copied")
	}
}

func TestCloneEmbeddedBlockEmptySlices(t *testing.T) {
	out := cloneEmbeddedBlock(EmbeddedBlock{})
	if out.Terminators != nil {
		t.Fatalf("expected nil terminators for empty input")
	}
	if out.HookCodes != nil {
		t.Fatalf("expected nil hook codes for empty input")
	}
}
