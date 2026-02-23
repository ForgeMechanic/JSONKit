package jsonkit

import "github.com/forgemechanic/jsonkit/exp/span"

// EmbeddedBlock defines a host range to parse as an embedded JSON fragment.
type EmbeddedBlock struct {
	// Start is the host offset where embedded parsing begins (inclusive).
	Start int64
	// End is the host offset where embedded parsing stops (exclusive).
	End int64
	// Terminators lists byte sequences that can terminate embedded parsing early.
	Terminators [][]byte
	// UseHostOffsets keeps diagnostics/spans in host coordinates when true.
	UseHostOffsets bool
	// DiagnosticHook customizes how embedded diagnostics are handled.
	DiagnosticHook DiagnosticHook
	// HookCodes limits DiagnosticHook invocations to matching diagnostic codes.
	HookCodes []string
}

// DiagnosticHook can suppress, replace, or terminate on embedded diagnostics.
type DiagnosticHook func(ctx DiagnosticContext) DiagnosticDecision

// DiagnosticContext describes the current embedded diagnostic.
type DiagnosticContext struct {
	// Diagnostic is the current diagnostic candidate.
	Diagnostic Diagnostic
	// Index is the 0-based diagnostic index in parse order.
	Index int
	// Depth is the parser recovery nesting depth at this diagnostic.
	Depth int
	// RecoveryEvents is the total number of recovery events observed so far.
	RecoveryEvents int
}

// DiagnosticDecision controls embedded diagnostic handling.
type DiagnosticDecision struct {
	// Suppress drops the diagnostic when true.
	Suppress bool
	// Replace substitutes the diagnostic with a new value when non-nil.
	Replace *Diagnostic
	// EndEmbeddedBlock terminates embedded parsing at this point when true.
	EndEmbeddedBlock bool
}

// EmbeddedMetadata reports effective embedded parse bounds.
type EmbeddedMetadata struct {
	// RequestedStart is the requested embedded start offset from options.
	RequestedStart int64
	// RequestedEnd is the requested embedded end offset from options.
	RequestedEnd int64
	// EffectiveStart is the actual embedded start offset after normalization.
	EffectiveStart int64
	// EffectiveEnd is the actual embedded end offset after normalization.
	EffectiveEnd int64
	// TerminatorHit reports whether parsing stopped due to a terminator.
	TerminatorHit bool
	// TerminatorSpan is the host span of the matched terminator when hit.
	TerminatorSpan Span
}

// EffectiveSpan returns the effective embedded span as a Span value.
func (m EmbeddedMetadata) EffectiveSpan() Span {
	return span.New(m.EffectiveStart, m.EffectiveEnd)
}

// HostToLocal converts a host offset to local embedded offset.
func (m EmbeddedMetadata) HostToLocal(off int64) (int64, bool) {
	if off < m.EffectiveStart || off > m.EffectiveEnd {
		return 0, false
	}
	return off - m.EffectiveStart, true
}

// LocalToHost converts a local embedded offset to host offset.
func (m EmbeddedMetadata) LocalToHost(off int64) (int64, bool) {
	if off < 0 || off > (m.EffectiveEnd-m.EffectiveStart) {
		return 0, false
	}
	return m.EffectiveStart + off, true
}

// WithEmbeddedBlock restricts Parse to an embedded block definition.
func WithEmbeddedBlock(block EmbeddedBlock) Option {
	b := cloneEmbeddedBlock(block)
	return func(c *config) {
		c.embeddedBlock = &b
	}
}

func cloneEmbeddedBlock(in EmbeddedBlock) EmbeddedBlock {
	out := in

	if len(in.Terminators) > 0 {
		out.Terminators = make([][]byte, 0, len(in.Terminators))
		for _, t := range in.Terminators {
			cp := append([]byte(nil), t...)
			out.Terminators = append(out.Terminators, cp)
		}
	}
	if len(in.HookCodes) > 0 {
		out.HookCodes = append([]string(nil), in.HookCodes...)
	}
	return out
}
