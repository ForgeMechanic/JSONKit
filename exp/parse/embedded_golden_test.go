package parse

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func TestEmbeddedGoldenDiagnosticsAndMetadata(t *testing.T) {
	pStrict := mustProfile(t, profile.ProfileStrict)

	tests := []struct {
		name string
		src  []byte
		opts Options
	}{
		{
			name: "missing_terminator",
			src:  []byte(`{"a":";"}`),
			opts: Options{
				Profile: pStrict,
				EmbeddedBlock: &EmbeddedBlock{
					Start:       0,
					Terminators: [][]byte{[]byte(";")},
				},
			},
		},
		{
			name: "host_offsets",
			src:  []byte(`pre {"a": }`),
			opts: Options{
				Profile: pStrict,
				EmbeddedBlock: &EmbeddedBlock{
					Start:          4,
					End:            11,
					UseHostOffsets: true,
				},
			},
		},
		{
			name: "hook_conflict",
			src:  []byte(`@`),
			opts: Options{
				Profile: pStrict,
				EmbeddedBlock: &EmbeddedBlock{
					Start:     0,
					HookCodes: []string{CodeExpectedValue},
					DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
						return EmbeddedDiagnosticDecision{Suppress: true, EndBlock: true}
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := ParseWithOptions(source.NewBytes(tt.name+".json", tt.src), tt.opts)
			got := renderEmbeddedSnapshot(res)

			path := filepath.Join("..", "..", "testdata", "golden", "embedded", tt.name+".txt")
			wantBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read golden file: %v", err)
			}
			want := normalizeNewlines(string(wantBytes))

			if got != want {
				t.Fatalf("snapshot mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", tt.name, got, want)
			}
		})
	}
}

func renderEmbeddedSnapshot(r Result) string {
	var b bytes.Buffer
	if r.Embedded != nil {
		_, _ = fmt.Fprintf(
			&b,
			"EMBEDDED requested=%d:%d effective=%d:%d terminator_hit=%t term_span=%d:%d\n",
			r.Embedded.RequestedStart,
			r.Embedded.RequestedEnd,
			r.Embedded.EffectiveStart,
			r.Embedded.EffectiveEnd,
			r.Embedded.TerminatorHit,
			r.Embedded.TerminatorSpan.Start,
			r.Embedded.TerminatorSpan.End,
		)
	} else {
		_, _ = b.WriteString("EMBEDDED <nil>\n")
	}

	for _, d := range r.Diagnostics {
		_, _ = fmt.Fprintf(&b, "%s %d:%d\n", d.Code, d.Span.Start, d.Span.End)
	}
	return normalizeNewlines(b.String())
}

func normalizeNewlines(in string) string {
	return string(bytes.ReplaceAll([]byte(in), []byte("\r\n"), []byte("\n")))
}
