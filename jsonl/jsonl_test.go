package jsonl

import (
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/sem"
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

func TestOpenAndRecordIndexingMixedLineEndings(t *testing.T) {
	src := source.NewBytes("r.jsonl", []byte("{\"a\":1}\r\n{\"b\":2}\n \t \r\n{\"c\":3}\n"))

	d, err := Open(src, Options{
		Profile:        mustProfile(t, profile.ProfileStrict),
		SkipBlankLines: true,
	})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	refs := d.Records()
	if len(refs) != 3 {
		t.Fatalf("expected 3 records with blank-line skip, got %d", len(refs))
	}
	if refs[0].Line != 1 || refs[1].Line != 2 || refs[2].Line != 4 {
		t.Fatalf("unexpected source line mapping: %+v", refs)
	}
	raw2, err := d.Raw(1)
	if err != nil {
		t.Fatalf("Raw error: %v", err)
	}
	if string(raw2) != "{\"b\":2}" {
		t.Fatalf("unexpected second raw line: %q", string(raw2))
	}
}

func TestRecordLazyParsingAndCaching(t *testing.T) {
	calls := 0

	src := source.NewBytes("lazy.jsonl", []byte("{\"a\":1}\n{\"b\":2}\n{\"c\":3}\n"))
	d, err := Open(src, Options{Profile: mustProfile(t, profile.ProfileStrict)})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	origParse := d.parseFn
	d.parseFn = func(src source.Source, p profile.Profile) parse.Result {
		calls++
		return origParse(src, p)
	}

	if calls != 0 {
		t.Fatalf("open should not parse lines")
	}
	_ = d.Records()
	if calls != 0 {
		t.Fatalf("record enumeration should not parse lines")
	}

	r1, err := d.Record(1)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected one parse after first record fetch, got %d", calls)
	}
	r1Again, err := d.Record(1)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected cached record parse, calls=%d", calls)
	}
	if !reflect.DeepEqual(r1.Diagnostics, r1Again.Diagnostics) {
		t.Fatalf("cached record mismatch")
	}

	_, err = d.Next(1)
	if err != nil {
		t.Fatalf("Next error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected second parse for different line, calls=%d", calls)
	}
}

func TestGlobalSpanMappingAndNavigation(t *testing.T) {
	input := "{\"ok\":1}\n{\"bad\": }\n{\"ok2\":2}\n"
	src := source.NewBytes("spans.jsonl", []byte(input))

	d, err := Open(src, Options{Profile: mustProfile(t, profile.ProfileStrict)})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	_, err = d.Prev(0)
	if err == nil {
		t.Fatalf("expected out-of-range for Prev(0)")
	}

	bad, err := d.Record(1)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if len(bad.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics for invalid record")
	}

	line2Start := int64(len("{\"ok\":1}\n"))
	for _, dg := range bad.Diagnostics {
		if dg.Span.Start < line2Start {
			t.Fatalf("diagnostic span not remapped to global coordinates: %+v", dg)
		}
	}
	if bad.Value.Span.Start < line2Start {
		t.Fatalf("value span not remapped to global coordinates: %+v", bad.Value.Span)
	}

	next, err := d.Next(1)
	if err != nil {
		t.Fatalf("Next error: %v", err)
	}
	if next.Ref.Index != 2 {
		t.Fatalf("unexpected next index: %d", next.Ref.Index)
	}
}

func TestRecordReturnsDeepCloneFromCache(t *testing.T) {
	src := source.NewBytes("clone.jsonl", []byte("{\"a\":1}\n"))
	d, err := Open(src, Options{Profile: mustProfile(t, profile.ProfileStrict)})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	rec1, err := d.Record(0)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if len(rec1.Raw) == 0 || len(rec1.Tree.Tokens()) == 0 || len(rec1.Tree.Nodes()) == 0 {
		t.Fatalf("expected populated record artifacts")
	}

	rec1.Raw[0] = 'x'
	rec1.Tree.Tokens()[0].Kind = lex.KindInvalid
	rec1.Tree.Nodes()[0].Children = nil
	rec1.Value.Kind = sem.KindInvalid

	rec2, err := d.Record(0)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if string(rec2.Raw) != "{\"a\":1}" {
		t.Fatalf("cached raw bytes were mutated: %q", string(rec2.Raw))
	}
	if rec2.Tree.Tokens()[0].Kind == lex.KindInvalid {
		t.Fatalf("cached tokens were mutated")
	}
	if rec2.Value.Kind != sem.KindObject {
		t.Fatalf("cached semantic value was mutated: %v", rec2.Value.Kind)
	}
}

func TestDefaultOptionsUsesStrictAndSkipBlank(t *testing.T) {
	src := source.NewBytes("defaults.jsonl", []byte(" \n{\"a\":1}\n"))
	d, err := Open(src, DefaultOptions())
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	if d.Count() != 1 {
		t.Fatalf("expected one record with default blank-line skip, got %d", d.Count())
	}

	r, err := d.Record(0)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	// strict parse of a strict line should be clean.
	if hasErrors(r.Diagnostics) {
		t.Fatalf("unexpected diagnostics in strict default: %+v", r.Diagnostics)
	}
	if r.Value.Kind != sem.KindObject {
		t.Fatalf("expected object value kind, got %v", r.Value.Kind)
	}
}

func TestOpenHonorsSkipBlankLinesFalse(t *testing.T) {
	src := source.NewBytes("no-skip.jsonl", []byte("{\"a\":1}\n\n{\"b\":2}\n"))
	d, err := Open(src, Options{
		Profile:        mustProfile(t, profile.ProfileStrict),
		SkipBlankLines: false,
	})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	refs := d.Records()
	if len(refs) != 3 {
		t.Fatalf("expected 3 records when SkipBlankLines=false, got %d", len(refs))
	}
	if refs[1].Line != 2 {
		t.Fatalf("expected blank line as record 2, got line=%d", refs[1].Line)
	}
	if refs[1].Span.Len() != 0 {
		t.Fatalf("expected blank-line record to have zero-length span, got %+v", refs[1].Span)
	}

	raw, err := d.Raw(1)
	if err != nil {
		t.Fatalf("Raw error: %v", err)
	}
	if len(raw) != 0 {
		t.Fatalf("expected blank-line raw record to be empty, got %q", string(raw))
	}

	rec, err := d.Record(1)
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}
	if !hasErrors(rec.Diagnostics) {
		t.Fatalf("expected diagnostics for blank-line record")
	}
}

func TestDefaultOptionsFunctionAndRecordSpan(t *testing.T) {
	opts := DefaultOptions()
	if opts.Profile.ID != profile.ProfileStrict {
		t.Fatalf("expected strict profile default, got %q", opts.Profile.ID)
	}
	if !opts.SkipBlankLines {
		t.Fatalf("expected SkipBlankLines default to true")
	}

	src := source.NewBytes("span.jsonl", []byte("{\"a\":1}\n{\"b\":2}\n"))
	d, err := Open(src, opts)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	first, ok := d.RecordSpan(0)
	if !ok {
		t.Fatalf("expected span for first record")
	}
	if first.Start != 0 || first.End <= first.Start {
		t.Fatalf("unexpected first record span: %+v", first)
	}

	if _, ok := d.RecordSpan(-1); ok {
		t.Fatalf("expected invalid index to fail")
	}
	if _, ok := d.RecordSpan(99); ok {
		t.Fatalf("expected out-of-range index to fail")
	}
}

func TestOpenNilAndNilDocumentMethods(t *testing.T) {
	if _, err := Open(nil, DefaultOptions()); err == nil {
		t.Fatalf("expected error for nil source")
	}

	var d *Document
	if d.Count() != 0 {
		t.Fatalf("nil document should report count 0")
	}
	if got := d.Records(); got != nil {
		t.Fatalf("nil document should return nil records")
	}
	if _, ok := d.RecordSpan(0); ok {
		t.Fatalf("nil document should not return spans")
	}
}

func hasErrors(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			return true
		}
	}
	return false
}
