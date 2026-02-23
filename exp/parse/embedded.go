package parse

import (
	"bytes"
	"io"
	"strings"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func parseEmbedded(src source.Source, opts Options) Result {
	if src == nil {
		return parseByMode(nil, opts.Profile, opts.RetentionMode)
	}

	start, end := embeddedBounds(src, opts.EmbeddedBlock)
	window := span.New(start, end)

	termEnd, termFound, termLen, extraDiag, ok := resolveEmbeddedTerminator(src, window, opts.EmbeddedBlock.Terminators)
	meta := EmbeddedMetadata{
		RequestedStart: window.Start,
		RequestedEnd:   window.End,
		EffectiveStart: start,
		EffectiveEnd:   start,
		TerminatorHit:  false,
		TerminatorSpan: span.New(0, 0),
	}
	if termFound {
		meta.TerminatorHit = true
		meta.TerminatorSpan = span.New(termEnd, termEnd+termLen)
	}
	if !ok {
		r := Result{
			Tree:        cst.NewTreeOwned(nil),
			Diagnostics: []diag.Diagnostic{extraDiag},
			Embedded:    &meta,
			Mode:        opts.RetentionMode,
		}
		if opts.EmbeddedBlock.UseHostOffsets {
			remapResultSpansToHost(&r, start)
		}
		return r
	}

	bounded, err := source.NewBounded(src, start, termEnd)
	if err != nil {
		r := Result{
			Tree:        cst.NewTreeOwned(nil),
			Diagnostics: []diag.Diagnostic{embeddedBlockInvalidDiag("failed to build embedded source window", start, termEnd)},
			Embedded:    &meta,
			Mode:        opts.RetentionMode,
		}
		if opts.EmbeddedBlock.UseHostOffsets {
			remapResultSpansToHost(&r, start)
		}
		return r
	}

	r := parseByMode(bounded, opts.Profile, opts.RetentionMode)
	if !termFound && len(opts.EmbeddedBlock.Terminators) > 0 {
		r.Diagnostics = append(r.Diagnostics, diag.New(
			CodeEmbeddedTerminatorMissing,
			"embedded block terminator not found before embedded block end",
			diag.SeverityError,
			span.New(bounded.Len(), bounded.Len()),
		))
	}
	if extraDiag.Code != "" {
		r.Diagnostics = append(r.Diagnostics, extraDiag)
	}
	r.Diagnostics = applyEmbeddedDiagnosticHook(
		r.Diagnostics,
		countRecoveryEvents(r.Diagnostics),
		opts.EmbeddedBlock,
	)
	meta.EffectiveEnd = termEnd
	r.Embedded = &meta
	if opts.EmbeddedBlock.UseHostOffsets {
		remapResultSpansToHost(&r, start)
	}
	return r
}

func resolveEmbeddedTerminator(
	src source.Source,
	window span.Span,
	terminators [][]byte,
) (end int64, found bool, termLen int64, extraDiag diag.Diagnostic, ok bool) {
	if len(terminators) == 0 {
		return window.End, false, 0, diag.Diagnostic{}, true
	}

	for _, term := range terminators {
		if len(term) == 0 {
			return window.End, false, 0, diag.New(
				CodeEmbeddedTerminatorConflict,
				"embedded terminators must not contain empty values",
				diag.SeverityError,
				span.New(0, 0),
			), false
		}
	}

	start, termIdx, found, err := findEarliestTerminator(src, window.Start, window.End, terminators)
	if err != nil {
		return window.End, false, 0, embeddedBlockInvalidDiag("failed to scan embedded block terminators", window.Start, window.End), false
	}
	if !found {
		return window.End, false, 0, diag.Diagnostic{}, true
	}
	return start, true, int64(len(terminators[termIdx])), diag.Diagnostic{}, true
}

func applyEmbeddedDiagnosticHook(
	in []diag.Diagnostic,
	recoveryEvents int,
	eb *EmbeddedBlock,
) []diag.Diagnostic {
	if eb == nil || eb.DiagnosticHook == nil || len(in) == 0 {
		return in
	}

	selected := make(map[string]struct{}, len(eb.HookCodes))
	for _, code := range eb.HookCodes {
		selected[code] = struct{}{}
	}

	out := make([]diag.Diagnostic, 0, len(in))
	for i := 0; i < len(in); i++ {
		d := in[i]
		if len(selected) > 0 {
			if _, ok := selected[d.Code]; !ok {
				out = append(out, d)
				continue
			}
		}

		ctx := EmbeddedDiagnosticContext{
			Diagnostic:     d,
			Index:          i,
			Depth:          0,
			RecoveryEvents: recoveryEvents,
		}

		decision, panicked := invokeEmbeddedDiagnosticHook(eb.DiagnosticHook, ctx)
		if panicked {
			out = append(out, d)
			out = append(out, diag.New(
				CodeEmbeddedHookInvalidDecision,
				"embedded diagnostic hook panicked",
				diag.SeverityError,
				d.Span,
			))
			continue
		}

		actions := 0
		if decision.Suppress {
			actions++
		}
		if decision.Replace != nil {
			actions++
		}
		if decision.EndBlock {
			actions++
		}
		if actions > 1 {
			out = append(out, d)
			out = append(out, diag.New(
				CodeEmbeddedHookConflict,
				"embedded diagnostic hook returned conflicting actions",
				diag.SeverityError,
				d.Span,
			))
			continue
		}
		if actions == 0 {
			out = append(out, d)
			continue
		}
		if decision.Suppress {
			continue
		}
		if decision.EndBlock {
			break
		}
		if !isValidReplacementDiagnostic(*decision.Replace) {
			out = append(out, d)
			out = append(out, diag.New(
				CodeEmbeddedHookInvalidDecision,
				"embedded diagnostic hook returned invalid replacement diagnostic",
				diag.SeverityError,
				d.Span,
			))
			continue
		}
		out = append(out, *decision.Replace)
	}

	return out
}

func countRecoveryEvents(diags []diag.Diagnostic) int {
	count := 0
	for _, d := range diags {
		if strings.HasPrefix(d.Code, "PARSE_") {
			count++
		}
	}
	return count
}

func invokeEmbeddedDiagnosticHook(
	hook EmbeddedDiagnosticHook,
	ctx EmbeddedDiagnosticContext,
) (decision EmbeddedDiagnosticDecision, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	decision = hook(ctx)
	return decision, false
}

func isValidReplacementDiagnostic(d diag.Diagnostic) bool {
	if d.Code == "" {
		return false
	}
	if d.Severity != diag.SeverityError && d.Severity != diag.SeverityWarning {
		return false
	}
	if d.Span.Start < 0 || d.Span.End < d.Span.Start {
		return false
	}
	return true
}

func remapResultSpansToHost(r *Result, delta int64) {
	if r == nil || delta == 0 {
		return
	}

	for i := range r.Diagnostics {
		r.Diagnostics[i].Span = shiftSpan(r.Diagnostics[i].Span, delta)
	}
	for i := 0; i < r.Tree.TokenCount(); i++ {
		tok, ok := r.Tree.Token(i)
		if !ok {
			continue
		}
		tok.Span = shiftSpan(tok.Span, delta)
		r.Tree.SetToken(i, tok)
	}
	for i := 0; i < r.Tree.NodeCount(); i++ {
		id := cst.NodeID(i)
		node, ok := r.Tree.Node(id)
		if !ok {
			continue
		}
		node.Span = shiftSpan(node.Span, delta)
		r.Tree.SetNode(id, node)
	}
}

func shiftSpan(sp span.Span, delta int64) span.Span {
	return span.New(sp.Start+delta, sp.End+delta)
}

type terminatorScanState uint8

const (
	termStateNormal terminatorScanState = iota
	termStateDoubleQuoted
	termStateSingleQuoted
	termStateLineComment
	termStateBlockComment
)

func findEarliestTerminator(
	src source.Source,
	start, end int64,
	terminators [][]byte,
) (at int64, termIdx int, found bool, err error) {
	if src == nil || start >= end || len(terminators) == 0 {
		return 0, -1, false, nil
	}

	maxLen := 0
	for _, t := range terminators {
		if len(t) > maxLen {
			maxLen = len(t)
		}
	}
	if maxLen == 0 {
		return 0, -1, false, nil
	}

	const chunkSize = 4096
	buf := make([]byte, chunkSize)
	recent := make([]byte, 0, maxLen)
	recentNormal := make([]bool, 0, maxLen)

	state := termStateNormal
	escape := false
	var prev byte
	hasPrev := false

	bestStart := int64(-1)
	bestIdx := -1

	for off := start; off < end; {
		remaining := end - off
		want := int64(len(buf))
		if remaining < want {
			want = remaining
		}

		n, readErr := src.ReadAt(buf[:int(want)], off)
		if n == 0 {
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return 0, -1, false, readErr
			}
			break
		}

		for i := 0; i < n; i++ {
			b := buf[i]
			pos := off + int64(i)

			isNormal := isNormalTerminatorByte(state, hasPrev, prev, b)
			state, escape = advanceTerminatorState(state, escape, hasPrev, prev, b)

			recent = append(recent, b)
			recentNormal = append(recentNormal, isNormal)
			if len(recent) > maxLen {
				recent = recent[len(recent)-maxLen:]
				recentNormal = recentNormal[len(recentNormal)-maxLen:]
			}

			curStart, curIdx, hasMatch := bestTerminatorAtPosition(recent, recentNormal, terminators, pos)
			if hasMatch && (bestStart < 0 || curStart < bestStart || (curStart == bestStart && curIdx < bestIdx)) {
				bestStart = curStart
				bestIdx = curIdx
			}

			// Once the scan position is far enough ahead, no future match can start
			// before the current best start.
			if bestStart >= 0 && pos-int64(maxLen)+1 > bestStart {
				return bestStart, bestIdx, true, nil
			}

			prev = b
			hasPrev = true
		}

		off += int64(n)
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return 0, -1, false, readErr
		}
	}

	if bestStart >= 0 {
		return bestStart, bestIdx, true, nil
	}
	return 0, -1, false, nil
}

func bestTerminatorAtPosition(
	recent []byte,
	recentNormal []bool,
	terminators [][]byte,
	pos int64,
) (start int64, idx int, ok bool) {
	bestStart := int64(-1)
	bestIdx := -1

	for i, term := range terminators {
		l := len(term)
		if l == 0 || len(recent) < l {
			continue
		}

		suffix := recent[len(recent)-l:]
		if !bytes.Equal(suffix, term) {
			continue
		}

		allNormal := true
		for _, normal := range recentNormal[len(recentNormal)-l:] {
			if !normal {
				allNormal = false
				break
			}
		}
		if !allNormal {
			continue
		}

		candidateStart := pos - int64(l) + 1
		if bestStart < 0 || candidateStart < bestStart || (candidateStart == bestStart && i < bestIdx) {
			bestStart = candidateStart
			bestIdx = i
		}
	}

	if bestStart < 0 {
		return 0, -1, false
	}
	return bestStart, bestIdx, true
}

func isNormalTerminatorByte(state terminatorScanState, hasPrev bool, prev, b byte) bool {
	if state != termStateNormal {
		return false
	}
	if b == '"' || b == '\'' {
		return false
	}
	if hasPrev && prev == '/' && (b == '/' || b == '*') {
		return false
	}
	return true
}

func advanceTerminatorState(state terminatorScanState, escape bool, hasPrev bool, prev, b byte) (terminatorScanState, bool) {
	switch state {
	case termStateNormal:
		if hasPrev && prev == '/' && b == '/' {
			return termStateLineComment, false
		}
		if hasPrev && prev == '/' && b == '*' {
			return termStateBlockComment, false
		}
		if b == '"' {
			return termStateDoubleQuoted, false
		}
		if b == '\'' {
			return termStateSingleQuoted, false
		}
		return termStateNormal, false
	case termStateDoubleQuoted:
		if escape {
			return termStateDoubleQuoted, false
		}
		if b == '\\' {
			return termStateDoubleQuoted, true
		}
		if b == '"' {
			return termStateNormal, false
		}
		return termStateDoubleQuoted, false
	case termStateSingleQuoted:
		if escape {
			return termStateSingleQuoted, false
		}
		if b == '\\' {
			return termStateSingleQuoted, true
		}
		if b == '\'' {
			return termStateNormal, false
		}
		return termStateSingleQuoted, false
	case termStateLineComment:
		if b == '\n' || b == '\r' {
			return termStateNormal, false
		}
		return termStateLineComment, false
	case termStateBlockComment:
		if hasPrev && prev == '*' && b == '/' {
			return termStateNormal, false
		}
		return termStateBlockComment, false
	default:
		return termStateNormal, false
	}
}
