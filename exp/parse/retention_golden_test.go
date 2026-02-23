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

func TestRetentionModeGoldenSnapshots(t *testing.T) {
	pStrict := mustProfile(t, profile.ProfileStrict)

	tests := []struct {
		name string
		src  []byte
		opts Options
	}{
		{
			name: "windowed_supported",
			src:  []byte(`{"a":1}`),
			opts: Options{
				Profile:       pStrict,
				RetentionMode: RetentionWindowedCST,
			},
		},
		{
			name: "out_of_range_unsupported",
			src:  []byte(`{"a":1}`),
			opts: Options{
				Profile:       pStrict,
				RetentionMode: RetentionMode(255),
			},
		},
		{
			name: "out_of_range_precedes_embedded_invalid",
			src:  []byte(`{"a":1}`),
			opts: Options{
				Profile:       pStrict,
				RetentionMode: RetentionMode(255),
				EmbeddedBlock: &EmbeddedBlock{
					Start: -1,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := ParseWithOptions(source.NewBytes(tt.name+".json", tt.src), tt.opts)
			got := renderRetentionSnapshot(res)

			path := filepath.Join("..", "..", "testdata", "golden", "retention", tt.name+".txt")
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

func renderRetentionSnapshot(r Result) string {
	var b bytes.Buffer
	_, _ = fmt.Fprintf(&b, "MODE %s\n", r.Mode)
	_, _ = fmt.Fprintf(
		&b,
		"ARTIFACTS nodes=%d tree_tokens=%d split_tokens=%d split_trivia=%d\n",
		len(r.Tree.Nodes()),
		len(r.Tree.Tokens()),
		len(r.Tokens),
		len(r.Trivia),
	)

	if r.Embedded == nil {
		_, _ = b.WriteString("EMBEDDED <nil>\n")
	} else {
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
	}

	_, _ = fmt.Fprintf(&b, "DIAGS %d\n", len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		// Compile-time guard: retention diagnostic spans must keep int64 offsets.
		var start int64 = d.Span.Start
		var end int64 = d.Span.End
		_ = start
		_ = end
		_, _ = fmt.Fprintf(&b, "%s %s %d:%d\n", d.Severity, d.Code, d.Span.Start, d.Span.End)
	}

	return normalizeNewlines(b.String())
}
