package jsonkit_test

import (
	"bytes"
	"testing"

	jsonkit "github.com/forgemechanic/jsonkit"
	compatjson "github.com/forgemechanic/jsonkit/compat/json"
)

func BenchmarkMarshalLayerStrictMedium(b *testing.B) {
	payload := makeBenchPayload(128)
	size := len(mustMarshalBenchPayload(payload))

	strictOpts := []jsonkit.EncodeOption{
		jsonkit.WithEncodeProfile(jsonkit.ProfileStrict),
	}
	json5Opts := []jsonkit.EncodeOption{
		jsonkit.WithEncodeProfile(jsonkit.ProfileJSON5),
		jsonkit.WithEncodeStringQuoteStyle(jsonkit.EncodeQuoteAuto),
		jsonkit.WithEncodeUnquotedKeys(true),
		jsonkit.WithEncodeTrailingCommas(true),
		jsonkit.WithEncodeMemberComments(map[string]string{
			"meta":  "metadata payload",
			"items": "item list",
		}, jsonkit.EncodeCommentBlock),
	}

	b.Run("root-compat", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			out, err := jsonkit.Marshal(payload)
			if err != nil {
				b.Fatalf("marshal failed: %v", err)
			}
			if len(out) == 0 {
				b.Fatalf("marshal produced empty output")
			}
		}
	})

	b.Run("compat-subpkg", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			out, err := compatjson.Marshal(payload)
			if err != nil {
				b.Fatalf("marshal failed: %v", err)
			}
			if len(out) == 0 {
				b.Fatalf("marshal produced empty output")
			}
		}
	})

	b.Run("root-advanced-strict", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			out, err := jsonkit.MarshalWithOptions(payload, strictOpts...)
			if err != nil {
				b.Fatalf("marshal with options failed: %v", err)
			}
			if len(out) == 0 {
				b.Fatalf("marshal produced empty output")
			}
		}
	})

	b.Run("root-advanced-json5-transform", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			out, err := jsonkit.MarshalWithOptions(payload, json5Opts...)
			if err != nil {
				b.Fatalf("marshal with options failed: %v", err)
			}
			if len(out) == 0 {
				b.Fatalf("marshal produced empty output")
			}
		}
	})
}

func BenchmarkEncoderLayerStrictMedium(b *testing.B) {
	payload := makeBenchPayload(128)
	size := len(mustMarshalBenchPayload(payload))
	json5Opts := []jsonkit.EncodeOption{
		jsonkit.WithEncodeProfile(jsonkit.ProfileJSON5),
		jsonkit.WithEncodeStringQuoteStyle(jsonkit.EncodeQuoteAuto),
		jsonkit.WithEncodeUnquotedKeys(true),
		jsonkit.WithEncodeTrailingCommas(true),
		jsonkit.WithEncodeMemberComments(map[string]string{
			"meta":  "metadata payload",
			"items": "item list",
		}, jsonkit.EncodeCommentBlock),
	}

	b.Run("root-compat-encoder", func(b *testing.B) {
		var buf bytes.Buffer
		enc := jsonkit.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			buf.Reset()
			if err := enc.Encode(payload); err != nil {
				b.Fatalf("encode failed: %v", err)
			}
			if buf.Len() == 0 {
				b.Fatalf("encode produced empty output")
			}
		}
	})

	b.Run("compat-subpkg-encoder", func(b *testing.B) {
		var buf bytes.Buffer
		enc := compatjson.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			buf.Reset()
			if err := enc.Encode(payload); err != nil {
				b.Fatalf("encode failed: %v", err)
			}
			if buf.Len() == 0 {
				b.Fatalf("encode produced empty output")
			}
		}
	})

	b.Run("root-advanced-json5-encoder", func(b *testing.B) {
		var buf bytes.Buffer
		enc := jsonkit.NewEncoderWithOptions(&buf, json5Opts...)
		b.ReportAllocs()
		b.SetBytes(int64(size))
		for i := 0; i < b.N; i++ {
			buf.Reset()
			if err := enc.Encode(payload); err != nil {
				b.Fatalf("encode failed: %v", err)
			}
			if buf.Len() == 0 {
				b.Fatalf("encode produced empty output")
			}
		}
	})
}

func BenchmarkMarshalLayerAdvancedJSON5TransformMedium(b *testing.B) {
	payload := makeBenchPayload(128)
	size := len(mustMarshalBenchPayload(payload))

	base := []jsonkit.EncodeOption{
		jsonkit.WithEncodeProfile(jsonkit.ProfileJSON5),
		jsonkit.WithEncodeStringQuoteStyle(jsonkit.EncodeQuoteAuto),
		jsonkit.WithEncodeUnquotedKeys(true),
		jsonkit.WithEncodeTrailingCommas(true),
	}
	withComments := append([]jsonkit.EncodeOption{}, base...)
	withComments = append(withComments, jsonkit.WithEncodeMemberComments(map[string]string{
		"meta":  "metadata payload",
		"items": "item list",
	}, jsonkit.EncodeCommentBlock))

	cases := []struct {
		name string
		opts []jsonkit.EncodeOption
	}{
		{name: "no-member-comments", opts: base},
		{name: "with-member-comments", opts: withComments},
	}

	for _, tc := range cases {
		tc := tc
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(size))
			for i := 0; i < b.N; i++ {
				out, err := jsonkit.MarshalWithOptions(payload, tc.opts...)
				if err != nil {
					b.Fatalf("marshal with options failed: %v", err)
				}
				if len(out) == 0 {
					b.Fatalf("marshal produced empty output")
				}
			}
		})
	}
}
