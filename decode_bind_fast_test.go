package jsonkit

import "testing"

func TestBindBytesRootRejectsNonJSONEscapeSequences(t *testing.T) {
	var out string
	if err := bindBytesRoot(&out, []byte(`"\x41"`), decodeConfig{}); err != errUnsupportedBinding {
		t.Fatalf("expected errUnsupportedBinding for non-JSON escape, got %v", err)
	}
}
