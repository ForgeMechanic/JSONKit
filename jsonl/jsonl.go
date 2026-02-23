// Package jsonl provides a standalone JSONL API layered on JSONKit primitives.
//
// It is intentionally separate from the root jsonkit facade surface: JSONL has
// different access/navigation patterns (record indexing + lazy record parsing)
// than single-document JSON APIs.
package jsonl

import (
	"errors"
	"fmt"
	"io"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/sem"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// ErrRecordOutOfRange reports an invalid record index.
var ErrRecordOutOfRange = errors.New("jsonl: record index out of range")

// Options configures JSONL document opening and record parsing.
type Options struct {
	// Profile selects the syntax/features used to parse each record.
	Profile profile.Profile
	// SkipBlankLines controls whether whitespace-only lines are omitted from records.
	// Default true.
	SkipBlankLines bool
}

// RecordRef points to a JSONL record location in the source.
type RecordRef struct {
	// Index is the 0-based record index in the JSONL document.
	Index int
	// Line is the 1-based source line number where the record begins.
	Line int
	// Span is the host byte span of the raw record line.
	Span span.Span
}

// Record is a parsed JSONL record with raw bytes and analysis artifacts.
type Record struct {
	// Ref identifies record position and span in the host source.
	Ref RecordRef
	// Raw is the raw record bytes for this line.
	Raw []byte
	// Tree is the parsed CST for the record.
	Tree cst.Tree
	// Value is the projected semantic value for the record.
	Value sem.Value
	// Diagnostics contains per-record parse diagnostics.
	Diagnostics []diag.Diagnostic
}

// Document indexes a JSONL source and lazily parses individual records.
type Document struct {
	src     source.Source
	profile profile.Profile
	lines   []lineInfo
	cache   []cacheEntry
	parseFn func(source.Source, profile.Profile) parse.Result
	projFn  func(source.Source, cst.Tree) sem.Result
}

type lineInfo struct {
	start int64
	end   int64
	line  int
}

type cacheEntry struct {
	ok     bool
	record Record
}

// DefaultOptions returns strict-profile JSONL options.
func DefaultOptions() Options {
	p, _ := profile.Lookup(profile.ProfileStrict)
	return Options{
		Profile:        p,
		SkipBlankLines: true,
	}
}

// Open indexes a JSONL source and returns a document handle.
func Open(src source.Source, opts Options) (*Document, error) {
	if src == nil {
		return nil, errors.New("jsonl: source is nil")
	}
	cfg := normalizeOptions(opts)

	lines, err := buildLineIndex(src, cfg.SkipBlankLines)
	if err != nil {
		return nil, err
	}

	return &Document{
		src:     src,
		profile: cfg.Profile,
		lines:   lines,
		cache:   make([]cacheEntry, len(lines)),
		parseFn: parse.Parse,
		projFn:  sem.Project,
	}, nil
}

// Count returns the number of indexed records.
func (d *Document) Count() int {
	if d == nil {
		return 0
	}
	return len(d.lines)
}

// Records returns references for all indexed records.
func (d *Document) Records() []RecordRef {
	if d == nil || len(d.lines) == 0 {
		return nil
	}
	out := make([]RecordRef, 0, len(d.lines))
	for i, ln := range d.lines {
		out = append(out, RecordRef{
			Index: i,
			Line:  ln.line,
			Span:  span.New(ln.start, ln.end),
		})
	}
	return out
}

// RecordSpan returns the host span of a record by index.
func (d *Document) RecordSpan(index int) (span.Span, bool) {
	if d == nil || index < 0 || index >= len(d.lines) {
		return span.Span{}, false
	}
	ln := d.lines[index]
	return span.New(ln.start, ln.end), true
}

// Raw returns raw bytes for a record by index.
func (d *Document) Raw(index int) ([]byte, error) {
	ln, err := d.line(index)
	if err != nil {
		return nil, err
	}
	return source.Slice(d.src, ln.start, ln.end)
}

// Record parses and returns a record by index.
func (d *Document) Record(index int) (Record, error) {
	ln, err := d.line(index)
	if err != nil {
		return Record{}, err
	}
	if d.cache[index].ok {
		return cloneRecord(d.cache[index].record), nil
	}

	raw, err := source.Slice(d.src, ln.start, ln.end)
	if err != nil {
		return Record{}, err
	}
	lineName := fmt.Sprintf("%s:%d", d.src.Name(), ln.line)
	lineSrc := source.NewBytes(lineName, raw)

	pr := d.parseFn(lineSrc, d.profile)
	semRes := d.projFn(lineSrc, pr.Tree)

	rec := Record{
		Ref: RecordRef{
			Index: index,
			Line:  ln.line,
			Span:  span.New(ln.start, ln.end),
		},
		Raw:         append([]byte(nil), raw...),
		Tree:        offsetTree(pr.Tree, ln.start),
		Value:       offsetValue(semRes.Root, ln.start),
		Diagnostics: offsetDiagnostics(pr.Diagnostics, ln.start),
	}
	d.cache[index] = cacheEntry{
		ok:     true,
		record: rec,
	}
	return cloneRecord(rec), nil
}

// Next returns the record after current.
func (d *Document) Next(current int) (Record, error) {
	return d.Record(current + 1)
}

// Prev returns the record before current.
func (d *Document) Prev(current int) (Record, error) {
	return d.Record(current - 1)
}

func (d *Document) line(index int) (lineInfo, error) {
	if d == nil || index < 0 || index >= len(d.lines) {
		return lineInfo{}, ErrRecordOutOfRange
	}
	return d.lines[index], nil
}

func normalizeOptions(in Options) Options {
	out := in
	if out.Profile.ID == "" {
		p, _ := profile.Lookup(profile.ProfileStrict)
		out.Profile = p
	}
	return out
}

func buildLineIndex(src source.Source, skipBlank bool) ([]lineInfo, error) {
	if src == nil || src.Len() == 0 {
		return nil, nil
	}

	const chunkSize = 64 * 1024
	buf := make([]byte, chunkSize)
	lines := make([]lineInfo, 0, 128)

	var (
		cursor   int64
		start    int64
		lineNo   = 1
		nonWS    bool
		prevByte byte
		prevOff  int64
		havePrev bool
	)

	for cursor < src.Len() {
		toRead := chunkSize
		remain := src.Len() - cursor
		if remain < int64(toRead) {
			toRead = int(remain)
		}

		n, err := src.ReadAt(buf[:toRead], cursor)
		if n > 0 {
			for i := 0; i < n; i++ {
				b := buf[i]
				off := cursor + int64(i)
				if b == '\n' {
					end := off
					if havePrev && prevByte == '\r' && prevOff == off-1 {
						end = off - 1
					}
					if !skipBlank || nonWS {
						lines = append(lines, lineInfo{start: start, end: end, line: lineNo})
					}
					start = off + 1
					lineNo++
					nonWS = false
				} else if !isWhitespaceByte(b) {
					nonWS = true
				}
				prevByte = b
				prevOff = off
				havePrev = true
			}
		}

		cursor += int64(n)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		if n == 0 {
			break
		}
	}

	if start < src.Len() {
		if !skipBlank || nonWS {
			lines = append(lines, lineInfo{start: start, end: src.Len(), line: lineNo})
		}
	}
	return lines, nil
}

func isWhitespaceByte(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

func offsetDiagnostics(in []diag.Diagnostic, delta int64) []diag.Diagnostic {
	if len(in) == 0 {
		return nil
	}
	out := make([]diag.Diagnostic, 0, len(in))
	for _, d := range in {
		cp := d
		cp.Span = span.New(cp.Span.Start+delta, cp.Span.End+delta)
		out = append(out, cp)
	}
	return out
}

func offsetTree(in cst.Tree, delta int64) cst.Tree {
	tokens := in.Tokens()
	for i := range tokens {
		tokens[i].Span = span.New(tokens[i].Span.Start+delta, tokens[i].Span.End+delta)
	}
	nodes := in.Nodes()
	out := cst.NewTreeOwned(tokens)
	out.ReserveNodes(len(nodes))
	for _, n := range nodes {
		n.Span = span.New(n.Span.Start+delta, n.Span.End+delta)
		out.AddNode(n)
	}
	out.SetRoot(in.Root())
	return out
}

func offsetValue(v sem.Value, delta int64) sem.Value {
	out := v
	out.Span = span.New(out.Span.Start+delta, out.Span.End+delta)
	if len(out.Object) > 0 {
		obj := make([]sem.Member, 0, len(out.Object))
		for _, m := range out.Object {
			cp := m
			cp.KeySpan = span.New(cp.KeySpan.Start+delta, cp.KeySpan.End+delta)
			cp.Span = span.New(cp.Span.Start+delta, cp.Span.End+delta)
			cp.Value = offsetValue(cp.Value, delta)
			obj = append(obj, cp)
		}
		out.Object = obj
	}
	if len(out.Array) > 0 {
		arr := make([]sem.Value, 0, len(out.Array))
		for _, child := range out.Array {
			arr = append(arr, offsetValue(child, delta))
		}
		out.Array = arr
	}
	return out
}

func cloneRecord(r Record) Record {
	out := r
	out.Raw = append([]byte(nil), r.Raw...)
	out.Diagnostics = append([]diag.Diagnostic(nil), r.Diagnostics...)
	out.Tree = cloneTree(r.Tree)
	out.Value = cloneValue(r.Value)
	return out
}

func cloneTree(in cst.Tree) cst.Tree {
	tokens := in.Tokens()
	out := cst.NewTreeOwned(tokens)
	nodes := in.Nodes()
	out.ReserveNodes(len(nodes))
	for _, n := range nodes {
		out.AddNode(n)
	}
	out.SetRoot(in.Root())
	return out
}

func cloneValue(v sem.Value) sem.Value {
	out := v
	if len(v.Object) > 0 {
		out.Object = make([]sem.Member, len(v.Object))
		for i := range v.Object {
			out.Object[i] = v.Object[i]
			out.Object[i].Value = cloneValue(v.Object[i].Value)
		}
	}
	if len(v.Array) > 0 {
		out.Array = make([]sem.Value, len(v.Array))
		for i := range v.Array {
			out.Array[i] = cloneValue(v.Array[i])
		}
	}
	if len(v.Path) > 0 {
		out.Path = append(sem.Path(nil), v.Path...)
	}
	return out
}
