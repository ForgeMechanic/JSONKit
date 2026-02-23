package formatter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func TestDefaultStyle(t *testing.T) {
	s := DefaultStyle()
	if s.Mode != ModeCompact {
		t.Fatalf("default mode: got %v want %v", s.Mode, ModeCompact)
	}
	if s.Comments != CommentDrop {
		t.Fatalf("default comment policy: got %v want %v", s.Comments, CommentDrop)
	}
	if s.Spaces != SpaceMinimal {
		t.Fatalf("default spaces policy: got %v want %v", s.Spaces, SpaceMinimal)
	}
	if s.Newline != NewlineLF {
		t.Fatalf("default newline: got %v want %v", s.Newline, NewlineLF)
	}
	if s.TrailingNL != TrailingNewlinePreserve {
		t.Fatalf("default trailing newline: got %v want %v", s.TrailingNL, TrailingNewlinePreserve)
	}
	if s.IndentKind != IndentSpaces || s.IndentWidth != 2 {
		t.Fatalf("default indent: got kind=%v width=%d", s.IndentKind, s.IndentWidth)
	}
	if s.BaseIndent != 0 {
		t.Fatalf("default base indent: got %d want 0", s.BaseIndent)
	}
	if s.EmitTrailingCommas {
		t.Fatalf("default emit trailing commas must be false")
	}
}

func TestFormatCompactDefaults(t *testing.T) {
	input := "{\n  //line\n  \"a\" : 1 , \"b\" : [1, 2 ] /*tail*/\n}\n"
	src := source.NewBytes("x.json", []byte(input))
	r := Format(src, Options{
		Profile: mustProfile(t, profile.ProfileJSONC),
		Style:   DefaultStyle(),
	})
	if len(r.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", r.Diagnostics)
	}
	if string(r.Output) != "{\"a\":1,\"b\":[1,2]}\n" {
		t.Fatalf("unexpected compact output: %q", string(r.Output))
	}
	if !r.Changed {
		t.Fatalf("expected Changed=true")
	}
}

func TestFormatPrettyIndentationAndNewlines(t *testing.T) {
	input := `{"a":{"b":1},"c":[1,2]}`

	t.Run("spaces width 2", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentDrop
		style.Spaces = SpaceStandard
		style.IndentKind = IndentSpaces
		style.IndentWidth = 2
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("a.json", []byte(input)), Options{
			Profile: mustProfile(t, profile.ProfileStrict),
			Style:   style,
		})
		want := "{\n  \"a\": {\n    \"b\": 1\n  },\n  \"c\": [\n    1,\n    2\n  ]\n}"
		if string(r.Output) != want {
			t.Fatalf("unexpected pretty output:\n%s", string(r.Output))
		}
	})

	t.Run("spaces width 4", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentDrop
		style.Spaces = SpaceStandard
		style.IndentKind = IndentSpaces
		style.IndentWidth = 4
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("a.json", []byte(input)), Options{
			Profile: mustProfile(t, profile.ProfileStrict),
			Style:   style,
		})
		if !strings.Contains(string(r.Output), "\n    \"a\": {\n") {
			t.Fatalf("expected 4-space indentation, got:\n%s", string(r.Output))
		}
	})

	t.Run("tabs indent", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentDrop
		style.Spaces = SpaceStandard
		style.IndentKind = IndentTabs
		style.IndentWidth = 2
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("a.json", []byte(input)), Options{
			Profile: mustProfile(t, profile.ProfileStrict),
			Style:   style,
		})
		if !strings.Contains(string(r.Output), "\n\t\"a\": {\n") {
			t.Fatalf("expected tab indentation, got:\n%s", string(r.Output))
		}
	})

	t.Run("base indent", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentDrop
		style.Spaces = SpaceStandard
		style.IndentKind = IndentSpaces
		style.IndentWidth = 2
		style.BaseIndent = 1
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("a.json", []byte(`{"a":1}`)), Options{
			Profile: mustProfile(t, profile.ProfileStrict),
			Style:   style,
		})
		want := "  {\n    \"a\": 1\n  }"
		if string(r.Output) != want {
			t.Fatalf("unexpected base-indent output:\n%s", string(r.Output))
		}
	})

	t.Run("CRLF", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentDrop
		style.Spaces = SpaceStandard
		style.Newline = NewlineCRLF
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("a.json", []byte(`{"a":1}`)), Options{
			Profile: mustProfile(t, profile.ProfileStrict),
			Style:   style,
		})
		if !strings.Contains(string(r.Output), "\r\n") {
			t.Fatalf("expected CRLF newlines, got %q", string(r.Output))
		}
	})
}

func TestFormatExplicitPrettyModeDoesNotCollideWithZeroValueStyle(t *testing.T) {
	r := Format(source.NewBytes("pretty-zero-style.json", []byte(`{"a":1}`)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style: Style{
			Mode: ModePretty,
		},
	})
	if len(r.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", r.Diagnostics)
	}
	if string(r.Output) != "{\n\"a\":1\n}" {
		t.Fatalf("expected pretty output with explicit ModePretty, got %q", string(r.Output))
	}
}

func TestFormatSpacePolicies(t *testing.T) {
	input := `{"a":1,"b":[1,2]}`

	minStyle := DefaultStyle()
	minStyle.Mode = ModeCompact
	minStyle.Comments = CommentDrop
	minStyle.Spaces = SpaceMinimal
	minStyle.TrailingNL = TrailingNewlineOmit
	min := Format(source.NewBytes("m.json", []byte(input)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   minStyle,
	})
	if string(min.Output) != `{"a":1,"b":[1,2]}` {
		t.Fatalf("unexpected minimal output: %q", string(min.Output))
	}

	stdStyle := minStyle
	stdStyle.Spaces = SpaceStandard
	std := Format(source.NewBytes("s.json", []byte(input)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   stdStyle,
	})
	if string(std.Output) != `{"a": 1, "b": [1, 2]}` {
		t.Fatalf("unexpected standard output: %q", string(std.Output))
	}
}

func TestFormatTrailingNewlinePolicies(t *testing.T) {
	style := DefaultStyle()
	style.TrailingNL = TrailingNewlinePreserve

	withNL := Format(source.NewBytes("with.json", []byte("{\"a\":1}\n")), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if !strings.HasSuffix(string(withNL.Output), "\n") {
		t.Fatalf("preserve should keep trailing newline")
	}

	withoutNL := Format(source.NewBytes("without.json", []byte("{\"a\":1}")), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if strings.HasSuffix(string(withoutNL.Output), "\n") {
		t.Fatalf("preserve should omit trailing newline when input has none")
	}

	style.TrailingNL = TrailingNewlineEnsure
	ensured := Format(source.NewBytes("ensure.json", []byte("{\"a\":1}")), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if !strings.HasSuffix(string(ensured.Output), "\n") {
		t.Fatalf("ensure should append trailing newline")
	}

	style.TrailingNL = TrailingNewlineOmit
	omitted := Format(source.NewBytes("omit.json", []byte("{\"a\":1}\n")), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if strings.HasSuffix(string(omitted.Output), "\n") {
		t.Fatalf("omit should remove trailing newline")
	}
}

func TestFormatCommentPolicies(t *testing.T) {
	t.Run("preserve pretty", func(t *testing.T) {
		input := "{//x\n\"a\":1,/*y*/\"b\":2}"
		style := DefaultStyle()
		style.Mode = ModePretty
		style.Comments = CommentPreserve
		style.Spaces = SpaceStandard
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("p.json", []byte(input)), Options{
			Profile: mustProfile(t, profile.ProfileJSONC),
			Style:   style,
		})
		want := "{\n  //x\n  \"a\": 1,\n  /*y*/\n  \"b\": 2\n}"
		if string(r.Output) != want {
			t.Fatalf("unexpected pretty comment preserve output:\n%s", string(r.Output))
		}
	})

	t.Run("comment error policy", func(t *testing.T) {
		style := DefaultStyle()
		style.Comments = CommentError
		r := Format(source.NewBytes("e.json", []byte("{/*x*/\"a\":1}")), Options{
			Profile: mustProfile(t, profile.ProfileJSONC),
			Style:   style,
		})
		if r.Output != nil {
			t.Fatalf("expected nil output on comment policy error")
		}
		if !hasDiagCode(r.Diagnostics, CodeCommentPolicyError) {
			t.Fatalf("expected %s diagnostic", CodeCommentPolicyError)
		}
	})

	t.Run("compact preserve line comment refused", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModeCompact
		style.Comments = CommentPreserve
		r := Format(source.NewBytes("cp.json", []byte("{//x\n\"a\":1}")), Options{
			Profile: mustProfile(t, profile.ProfileJSONC),
			Style:   style,
		})
		if r.Output != nil {
			t.Fatalf("expected nil output for compact preserve line comments")
		}
		if !hasDiagCode(r.Diagnostics, CodeCommentPolicyError) {
			t.Fatalf("expected %s diagnostic", CodeCommentPolicyError)
		}
	})

	t.Run("compact line comment conversion", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModeCompact
		style.Comments = CommentConvertLineToBlock
		style.TrailingNL = TrailingNewlineOmit

		r := Format(source.NewBytes("c.json", []byte("{//x\n\"a\":1}")), Options{
			Profile: mustProfile(t, profile.ProfileJSONC),
			Style:   style,
		})
		if string(r.Output) != "{/*x*/\"a\":1}" {
			t.Fatalf("unexpected converted output: %q", string(r.Output))
		}
	})

	t.Run("unsafe conversion refused", func(t *testing.T) {
		style := DefaultStyle()
		style.Mode = ModeCompact
		style.Comments = CommentConvertLineToBlock
		r := Format(source.NewBytes("u.json", []byte("{//bad */ x\n\"a\":1}")), Options{
			Profile: mustProfile(t, profile.ProfileJSONC),
			Style:   style,
		})
		if r.Output != nil {
			t.Fatalf("expected nil output for unsafe conversion")
		}
		if !hasDiagCode(r.Diagnostics, CodeCommentConversionUnsafe) {
			t.Fatalf("expected %s diagnostic", CodeCommentConversionUnsafe)
		}
	})
}

func TestFormatInvalidInputBehavior(t *testing.T) {
	input := `{ "a": }`
	style := DefaultStyle()
	style.TrailingNL = TrailingNewlineOmit

	refused := Format(source.NewBytes("bad.json", []byte(input)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if refused.Output != nil {
		t.Fatalf("expected nil output when invalid input is refused")
	}
	if refused.Changed {
		t.Fatalf("changed must be false when formatter refuses invalid input")
	}
	if !hasDiagCode(refused.Diagnostics, CodeRefusedInvalidInput) {
		t.Fatalf("expected %s diagnostic", CodeRefusedInvalidInput)
	}

	allowed1 := Format(source.NewBytes("bad.json", []byte(input)), Options{
		Profile:      mustProfile(t, profile.ProfileStrict),
		Style:        style,
		AllowInvalid: true,
	})
	allowed2 := Format(source.NewBytes("bad.json", []byte(input)), Options{
		Profile:      mustProfile(t, profile.ProfileStrict),
		Style:        style,
		AllowInvalid: true,
	})

	if allowed1.Output == nil || allowed2.Output == nil {
		t.Fatalf("expected best-effort output with AllowInvalid=true")
	}
	if !bytes.Equal(allowed1.Output, allowed2.Output) {
		t.Fatalf("allow-invalid output must be deterministic")
	}
}

func TestFormatChangedFlag(t *testing.T) {
	style := DefaultStyle()
	style.TrailingNL = TrailingNewlineOmit

	noChange := Format(source.NewBytes("same.json", []byte(`{"a":1}`)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if noChange.Changed {
		t.Fatalf("expected Changed=false when output equals input")
	}

	changed := Format(source.NewBytes("changed.json", []byte("{ \"a\" : 1 }")), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if !changed.Changed {
		t.Fatalf("expected Changed=true when output differs")
	}
}

func TestFormatTrailingCommasPretty(t *testing.T) {
	input := `{"a":1,"b":2}`
	style := DefaultStyle()
	style.Mode = ModePretty
	style.Comments = CommentDrop
	style.Spaces = SpaceStandard
	style.TrailingNL = TrailingNewlineOmit

	noTrailing := Format(source.NewBytes("a.json", []byte(input)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if strings.Contains(string(noTrailing.Output), ",\n}") {
		t.Fatalf("did not expect trailing comma when EmitTrailingCommas=false")
	}

	style.EmitTrailingCommas = true
	withTrailing := Format(source.NewBytes("b.json", []byte(input)), Options{
		Profile: mustProfile(t, profile.ProfileStrict),
		Style:   style,
	})
	if !strings.Contains(string(withTrailing.Output), ",\n}") {
		t.Fatalf("expected deterministic trailing comma in pretty multiline mode")
	}
}

func hasDiagCode(diags []diag.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}
