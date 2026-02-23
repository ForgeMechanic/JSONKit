package parse

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// Options is part of the experimental JSONKit API.
type Options struct {
	Profile       profile.Profile
	RetentionMode RetentionMode
	EmbeddedBlock *EmbeddedBlock
}

// RetentionMode is part of the experimental JSONKit API.
type RetentionMode uint8

const (
	// RetentionFullCST is an experimental JSONKit constant.
	RetentionFullCST RetentionMode = iota
	// RetentionTokens is an experimental JSONKit constant.
	RetentionTokens
	// RetentionStructural is an experimental JSONKit constant.
	RetentionStructural
	// RetentionWindowedCST is an experimental JSONKit constant.
	RetentionWindowedCST
	// RetentionValidateOnly is an experimental JSONKit constant.
	RetentionValidateOnly
)

const retentionUnsupportedMessage = "requested retention mode is not supported in this build"

func (m RetentionMode) String() string {
	switch m {
	case RetentionFullCST:
		return "full_cst"
	case RetentionTokens:
		return "tokens"
	case RetentionStructural:
		return "structural"
	case RetentionWindowedCST:
		return "windowed_cst"
	case RetentionValidateOnly:
		return "validate_only"
	default:
		return fmt.Sprintf("retention_mode(%d)", uint8(m))
	}
}

// EmbeddedBlock is part of the experimental JSONKit API.
type EmbeddedBlock struct {
	Start          int64
	End            int64
	Terminators    [][]byte
	UseHostOffsets bool
	DiagnosticHook EmbeddedDiagnosticHook
	HookCodes      []string
}

// EmbeddedDiagnosticContext is part of the experimental JSONKit API.
type EmbeddedDiagnosticContext struct {
	Diagnostic     diag.Diagnostic
	Index          int
	Depth          int
	RecoveryEvents int
}

// EmbeddedDiagnosticDecision is part of the experimental JSONKit API.
type EmbeddedDiagnosticDecision struct {
	Suppress bool
	Replace  *diag.Diagnostic
	EndBlock bool
}

// EmbeddedDiagnosticHook is part of the experimental JSONKit API.
type EmbeddedDiagnosticHook func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision

// EmbeddedMetadata is part of the experimental JSONKit API.
type EmbeddedMetadata struct {
	RequestedStart int64
	RequestedEnd   int64
	EffectiveStart int64
	EffectiveEnd   int64
	TerminatorHit  bool
	TerminatorSpan span.Span
}

func (m EmbeddedMetadata) EffectiveSpan() span.Span {
	return span.New(m.EffectiveStart, m.EffectiveEnd)
}

func (m EmbeddedMetadata) HostToLocal(off int64) (int64, bool) {
	if off < m.EffectiveStart || off > m.EffectiveEnd {
		return 0, false
	}
	return off - m.EffectiveStart, true
}

func (m EmbeddedMetadata) LocalToHost(off int64) (int64, bool) {
	if off < 0 || off > (m.EffectiveEnd-m.EffectiveStart) {
		return 0, false
	}
	return m.EffectiveStart + off, true
}

func validateOptions(src source.Source, opts Options) (diag.Diagnostic, bool) {
	if !isSupportedRetentionMode(opts.RetentionMode) {
		return retentionUnsupportedDiagnostic(), true
	}

	if opts.EmbeddedBlock == nil {
		return diag.Diagnostic{}, false
	}

	eb := opts.EmbeddedBlock
	srcLength := srcLen(src)
	if eb.Start < 0 {
		return embeddedBlockInvalidDiag("embedded block start must be >= 0", eb.Start, eb.Start), true
	}
	if eb.End < 0 {
		return embeddedBlockInvalidDiag("embedded block end must be >= 0", eb.End, eb.End), true
	}
	if eb.End != 0 && eb.End < eb.Start {
		return embeddedBlockInvalidDiag("embedded block end must be >= start", eb.Start, eb.End), true
	}
	if eb.Start > srcLength {
		return embeddedBlockInvalidDiag("embedded block start is beyond source length", eb.Start, eb.Start), true
	}
	if eb.End != 0 && eb.End > srcLength {
		return embeddedBlockInvalidDiag("embedded block end is beyond source length", eb.Start, eb.End), true
	}

	return diag.Diagnostic{}, false
}

func embeddedBlockInvalidDiag(msg string, start, end int64) diag.Diagnostic {
	return diag.New(CodeEmbeddedBlockInvalid, msg, diag.SeverityError, span.New(start, end))
}

func embeddedBounds(src source.Source, eb *EmbeddedBlock) (int64, int64) {
	start := eb.Start
	end := eb.End
	if end == 0 {
		end = srcLen(src)
	}
	return start, end
}

func isSupportedRetentionMode(mode RetentionMode) bool {
	return mode == RetentionFullCST ||
		mode == RetentionWindowedCST ||
		mode == RetentionValidateOnly ||
		mode == RetentionTokens ||
		mode == RetentionStructural
}

func retentionUnsupportedDiagnostic() diag.Diagnostic {
	return diag.New(
		CodeRetentionUnsupported,
		retentionUnsupportedMessage,
		diag.SeverityError,
		span.New(0, 0),
	)
}
