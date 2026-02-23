package jsonkit

import (
	"fmt"
	"reflect"

	"github.com/forgemechanic/jsonkit/exp/diag"
	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/span"
)

const (
	diagCodeNilSource      = "JKIT0001"
	diagCodeUnknownProfile = "JKIT0002"
)

// Parse lexes and parses a source document using the selected profile/options.
//
// Parse never panics on language errors. Language issues are returned as
// diagnostics in the Result. Operational failures (for example, a nil Source)
// are also surfaced as diagnostics.
func Parse(src Source, opts ...Option) Result {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}

	out := Result{
		profile: ProfileID(cfg.profileID),
		mode:    RetentionMode(cfg.retentionMode),
	}

	if isNilSource(src) {
		out.diagnostics = append(out.diagnostics, diag.New(
			diagCodeNilSource,
			"source is nil",
			diag.SeverityError,
			span.New(0, 0),
		))
		return out
	}

	p, ok := profile.Lookup(cfg.profileID)
	if !ok {
		out.diagnostics = append(out.diagnostics, diag.New(
			diagCodeUnknownProfile,
			fmt.Sprintf("unknown profile: %q", cfg.profileID),
			diag.SeverityError,
			span.New(0, 0),
		))
		out.profile = ProfileStrict
		return out
	}

	expOpts := expparse.Options{
		Profile:       p,
		RetentionMode: cfg.retentionMode,
	}
	if cfg.embeddedBlock != nil {
		expOpts.EmbeddedBlock = mapEmbeddedBlock(*cfg.embeddedBlock)
	}

	pr := expparse.ParseWithOptions(src, expOpts)
	out.diagnostics = append(out.diagnostics, pr.Diagnostics...)
	out.mode = RetentionMode(pr.Mode)
	out.tree = pr.Tree
	out.tokens = append([]Token(nil), pr.Tokens...)
	out.trivia = append([]Token(nil), pr.Trivia...)
	if pr.Embedded != nil {
		em := mapEmbeddedMetadata(*pr.Embedded)
		out.embedded = &em
	}

	return out
}

func isNilSource(src Source) bool {
	if src == nil {
		return true
	}
	v := reflect.ValueOf(src)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

func mapEmbeddedBlock(in EmbeddedBlock) *expparse.EmbeddedBlock {
	out := &expparse.EmbeddedBlock{
		Start:          in.Start,
		End:            in.End,
		Terminators:    cloneTerminatorList(in.Terminators),
		UseHostOffsets: in.UseHostOffsets,
		HookCodes:      append([]string(nil), in.HookCodes...),
	}
	if in.DiagnosticHook != nil {
		out.DiagnosticHook = func(ctx expparse.EmbeddedDiagnosticContext) expparse.EmbeddedDiagnosticDecision {
			d := in.DiagnosticHook(DiagnosticContext{
				Diagnostic:     ctx.Diagnostic,
				Index:          ctx.Index,
				Depth:          ctx.Depth,
				RecoveryEvents: ctx.RecoveryEvents,
			})

			mapped := expparse.EmbeddedDiagnosticDecision{
				Suppress: d.Suppress,
				EndBlock: d.EndEmbeddedBlock,
			}
			if d.Replace != nil {
				repl := *d.Replace
				mapped.Replace = &repl
			}
			return mapped
		}
	}
	return out
}

func mapEmbeddedMetadata(in expparse.EmbeddedMetadata) EmbeddedMetadata {
	return EmbeddedMetadata{
		RequestedStart: in.RequestedStart,
		RequestedEnd:   in.RequestedEnd,
		EffectiveStart: in.EffectiveStart,
		EffectiveEnd:   in.EffectiveEnd,
		TerminatorHit:  in.TerminatorHit,
		TerminatorSpan: in.TerminatorSpan,
	}
}

func cloneTerminatorList(in [][]byte) [][]byte {
	if len(in) == 0 {
		return nil
	}
	out := make([][]byte, 0, len(in))
	for _, term := range in {
		out = append(out, append([]byte(nil), term...))
	}
	return out
}
