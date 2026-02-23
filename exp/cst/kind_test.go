package cst

import "testing"

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{KindDocument, "Document"},
		{KindObject, "Object"},
		{KindArray, "Array"},
		{KindMember, "Member"},
		{KindValue, "Value"},
		{KindString, "String"},
		{KindNumber, "Number"},
		{KindTrue, "True"},
		{KindFalse, "False"},
		{KindNull, "Null"},
		{KindIdentifier, "Identifier"},
		{KindInvalid, "Invalid"},
	}

	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Fatalf("kind %d: got %q want %q", tt.kind, got, tt.want)
		}
	}
}

func TestKindStringUnknown(t *testing.T) {
	got := Kind(999).String()
	if got != "Kind(999)" {
		t.Fatalf("unexpected fallback string: %q", got)
	}
}
