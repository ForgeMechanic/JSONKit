package lex

import (
	"errors"
	"fmt"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

//go:noinline
func callRawCodeString(c RawErrorCode) string { return c.String() }

//go:noinline
func callRawErrorString(err error) string { return err.Error() }

func TestRawBytesAndString(t *testing.T) {
	src := source.NewBytes("x.json", []byte(`{"a":1}`))
	tok := Token{Kind: KindString, Span: span.New(1, 4)}

	b, err := RawBytes(src, tok)
	if err != nil {
		t.Fatalf("RawBytes error: %v", err)
	}
	if string(b) != `"a"` {
		t.Fatalf("unexpected raw bytes: %q", string(b))
	}

	s, err := RawString(src, tok)
	if err != nil {
		t.Fatalf("RawString error: %v", err)
	}
	if s != `"a"` {
		t.Fatalf("unexpected raw string: %q", s)
	}
}

func TestRawBytesErrorsDeterministic(t *testing.T) {
	src := source.NewBytes("x.json", []byte(`{}`))

	t.Run("nil source", func(t *testing.T) {
		_, err := RawBytes(nil, Token{Span: span.Span{Start: 0, End: 1}})
		var rerr *RawError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected *RawError, got %T", err)
		}
		if rerr.Code != RawErrNilSource {
			t.Fatalf("unexpected code: %s", rerr.Code)
		}
		if callRawErrorString(err) != "lex raw error (nil_source): start=0 end=1 len=0" {
			t.Fatalf("unexpected message: %q", callRawErrorString(err))
		}
	})

	t.Run("bad span out of bounds", func(t *testing.T) {
		_, err := RawBytes(src, Token{Span: span.Span{Start: 0, End: 10}})
		var rerr *RawError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected *RawError, got %T", err)
		}
		if rerr.Code != RawErrBadSpan {
			t.Fatalf("unexpected code: %s", rerr.Code)
		}
		if callRawErrorString(err) != "lex raw error (bad_span): start=0 end=10 len=2" {
			t.Fatalf("unexpected message: %q", callRawErrorString(err))
		}
	})
}

type failingRawSource struct {
	size int64
	err  error
}

func (s failingRawSource) Name() string { return "failing" }
func (s failingRawSource) Len() int64   { return s.size }
func (s failingRawSource) ReadAt(p []byte, _ int64) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), s.err
}

func TestRawBytesSourceReadErrorAndUnknownCodeString(t *testing.T) {
	expected := fmt.Errorf("boom")
	src := failingRawSource{size: 4, err: expected}
	tok := Token{Kind: KindString, Span: span.New(0, 2)}

	_, err := RawBytes(src, tok)
	var rerr *RawError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *RawError, got %T", err)
	}
	if rerr.Code != RawErrSourceRead {
		t.Fatalf("unexpected code: %v", rerr.Code)
	}
	if !errors.Is(rerr.Err, expected) {
		t.Fatalf("expected wrapped read error, got %v", rerr.Err)
	}
	if callRawCodeString(RawErrorCode(200)) != "unknown_code(200)" {
		t.Fatalf("unexpected unknown code string")
	}
}
