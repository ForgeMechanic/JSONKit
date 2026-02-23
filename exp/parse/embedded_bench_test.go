package parse

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func BenchmarkParseEmbeddedWindowSizes(b *testing.B) {
	p := mustProfileBench(profile.ProfileStrict)
	cases := []struct {
		name string
		size int
	}{
		{name: "small", size: 1 << 10},
		{name: "medium", size: 32 << 10},
		{name: "large", size: 256 << 10},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			block := makeJSONObjectApprox(tc.size)
			src := newEmbeddedHostSource(block, 64, 64)
			start := int64(64)
			end := start + int64(len(block))

			opts := Options{
				Profile: p,
				EmbeddedBlock: &EmbeddedBlock{
					Start: start,
					End:   end,
				},
			}

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = ParseWithOptions(src, opts)
			}
		})
	}
}

func BenchmarkParseEmbeddedBoundedVsFullHost(b *testing.B) {
	p := mustProfileBench(profile.ProfileStrict)
	block := makeJSONObjectApprox(8 << 10)
	src := newEmbeddedHostSource(block, 1<<20, 1<<20)
	start := int64(1 << 20)
	end := start + int64(len(block))

	b.Run("full_source_parse", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = Parse(src, p)
		}
	})

	b.Run("embedded_bounded_parse", func(b *testing.B) {
		opts := Options{
			Profile: p,
			EmbeddedBlock: &EmbeddedBlock{
				Start: start,
				End:   end,
			},
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = ParseWithOptions(src, opts)
		}
	})
}

func BenchmarkParseEmbeddedHookOverhead(b *testing.B) {
	p := mustProfileBench(profile.ProfileStrict)
	block := bytes.Repeat([]byte("@"), 4096)
	src := newEmbeddedHostSource(block, 0, 0)

	base := EmbeddedBlock{Start: 0}
	b.Run("disabled", func(b *testing.B) {
		opts := Options{
			Profile:       p,
			EmbeddedBlock: &base,
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = ParseWithOptions(src, opts)
		}
	})

	b.Run("selective", func(b *testing.B) {
		eb := base
		eb.HookCodes = []string{CodeExpectedValue}
		eb.DiagnosticHook = func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
			return EmbeddedDiagnosticDecision{}
		}
		opts := Options{
			Profile:       p,
			EmbeddedBlock: &eb,
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = ParseWithOptions(src, opts)
		}
	})

	b.Run("all", func(b *testing.B) {
		eb := base
		eb.DiagnosticHook = func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
			return EmbeddedDiagnosticDecision{}
		}
		opts := Options{
			Profile:       p,
			EmbeddedBlock: &eb,
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = ParseWithOptions(src, opts)
		}
	})
}

func makeJSONObjectApprox(targetBytes int) []byte {
	if targetBytes < 2 {
		return []byte("{}")
	}
	var sb strings.Builder
	sb.Grow(targetBytes + targetBytes/4)
	sb.WriteByte('{')
	i := 0
	for sb.Len() < targetBytes-1 {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('"')
		sb.WriteByte('k')
		sb.WriteString(strconv.Itoa(i))
		sb.WriteString(`":`)
		sb.WriteString(strconv.Itoa(i))
		i++
	}
	sb.WriteByte('}')
	return []byte(sb.String())
}

func newEmbeddedHostSource(block []byte, prefixLen, suffixLen int) *source.BytesSource {
	total := make([]byte, 0, prefixLen+len(block)+suffixLen)
	if prefixLen > 0 {
		total = append(total, bytes.Repeat([]byte(" "), prefixLen)...)
	}
	total = append(total, block...)
	if suffixLen > 0 {
		total = append(total, bytes.Repeat([]byte(" "), suffixLen)...)
	}
	return source.NewBytes("embedded-bench.json", total)
}
