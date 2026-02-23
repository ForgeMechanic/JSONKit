package numutil

import "testing"

func TestMaxInt(t *testing.T) {
	if MaxInt() <= 0 {
		t.Fatalf("expected positive MaxInt, got %d", MaxInt())
	}
	if MaxInt() < int(^uint32(0)>>1) {
		t.Fatalf("expected MaxInt to be at least 32-bit max int, got %d", MaxInt())
	}
}
