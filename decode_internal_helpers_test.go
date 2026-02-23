package jsonkit

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/sem"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestBindNullAndArrayHelpers(t *testing.T) {
	m := map[string]int{"a": 1}
	mv := reflect.ValueOf(&m).Elem()
	if err := bindNull(mv); err != nil {
		t.Fatalf("bindNull map failed: %v", err)
	}
	if m != nil {
		t.Fatalf("expected map to be nil after bindNull")
	}

	x := 7
	xv := reflect.ValueOf(&x).Elem()
	if err := bindNull(xv); err != nil {
		t.Fatalf("bindNull scalar failed: %v", err)
	}
	if x != 7 {
		t.Fatalf("expected scalar destination to remain unchanged, got %d", x)
	}

	src := []sem.Value{
		{Kind: sem.KindNumber, Number: "1", Span: span.New(0, 1)},
		{Kind: sem.KindNumber, Number: "2", Span: span.New(2, 3)},
	}

	var s []int
	sv := reflect.ValueOf(&s).Elem()
	if err := bindArray(sv, src, decodeConfig{}, span.New(0, 4)); err != nil {
		t.Fatalf("bindArray slice failed: %v", err)
	}
	if !reflect.DeepEqual(s, []int{1, 2}) {
		t.Fatalf("unexpected bound slice: %#v", s)
	}

	var a [1]int
	av := reflect.ValueOf(&a).Elem()
	if err := bindArray(av, src, decodeConfig{}, span.New(0, 4)); err != nil {
		t.Fatalf("bindArray array failed: %v", err)
	}
	if a[0] != 1 {
		t.Fatalf("expected first array element to decode, got %#v", a)
	}

	bad := 0
	err := bindArray(reflect.ValueOf(&bad).Elem(), src, decodeConfig{}, span.New(0, 4))
	var ute *json.UnmarshalTypeError
	if !errors.As(err, &ute) {
		t.Fatalf("expected UnmarshalTypeError, got %v", err)
	}
}

func TestStringTagDecodeHelpers(t *testing.T) {
	var n int
	err := bindIntoStringTagged(
		reflect.ValueOf(&n).Elem(),
		sem.Value{Kind: sem.KindString, String: "12"},
		decodeConfig{},
	)
	if err != nil {
		t.Fatalf("bindIntoStringTagged int failed: %v", err)
	}
	if n != 12 {
		t.Fatalf("unexpected integer decode result: %d", n)
	}

	var p *int
	err = bindIntoStringTagged(
		reflect.ValueOf(&p).Elem(),
		sem.Value{Kind: sem.KindNull},
		decodeConfig{},
	)
	if err != nil {
		t.Fatalf("bindIntoStringTagged pointer null failed: %v", err)
	}
	if p != nil {
		t.Fatalf("expected nil pointer result")
	}

	var b bool
	if err := decodeStringTaggedValue(reflect.ValueOf(&b).Elem(), "true"); err != nil || !b {
		t.Fatalf("expected bool decode via string tag, err=%v value=%v", err, b)
	}

	var s string
	if err := decodeStringTaggedValue(reflect.ValueOf(&s).Elem(), `"x"`); err != nil || s != "x" {
		t.Fatalf("expected string decode via string tag, err=%v value=%q", err, s)
	}

	var num json.Number
	if err := decodeStringTaggedValue(reflect.ValueOf(&num).Elem(), "123"); err != nil || string(num) != "123" {
		t.Fatalf("expected json.Number decode via string tag, err=%v value=%q", err, num)
	}

	if err := decodeStringTaggedValue(reflect.ValueOf(&n).Elem(), "bad"); err == nil {
		t.Fatalf("expected invalid string-tag value error")
	}

	err = bindIntoStringTagged(
		reflect.ValueOf(&n).Elem(),
		sem.Value{Kind: sem.KindNumber, Number: "12"},
		decodeConfig{},
	)
	if err == nil {
		t.Fatalf("expected unquoted ,string error")
	}
}

func TestDecodeTypeErrorHelpers(t *testing.T) {
	err := unmarshalTypeError(
		sem.Value{Kind: sem.KindArray, Span: span.New(4, 8)},
		reflect.TypeOf(""),
	)
	var ute *json.UnmarshalTypeError
	if !errors.As(err, &ute) {
		t.Fatalf("expected UnmarshalTypeError, got %v", err)
	}
	if ute.Value != "array" || ute.Offset != 5 {
		t.Fatalf("unexpected unmarshalTypeError content: %+v", ute)
	}

	err = unmarshalTypeErrorForKind("bool", reflect.TypeOf(0))
	if !errors.As(err, &ute) || ute.Value != "bool" {
		t.Fatalf("unexpected unmarshalTypeErrorForKind: %v", err)
	}

	if got := semKindString(sem.KindObject); got != "object" {
		t.Fatalf("unexpected sem kind string: %q", got)
	}
	if got := semKindString(sem.Kind(255)); got != "invalid" {
		t.Fatalf("unexpected default sem kind string: %q", got)
	}

	if off := offsetForSpan(span.Span{Start: -4, End: -1}); off != 1 {
		t.Fatalf("unexpected negative span offset mapping: %d", off)
	}
}

func TestByteBinderHelperBranches(t *testing.T) {
	b := &byteBinder{
		data: []byte(`{"n":1,"arr":[2,null,true,false,"x"]}`),
		cfg:  decodeConfig{useNumber: true},
	}
	v, err := b.parseAny()
	if err != nil {
		t.Fatalf("parseAny failed: %v", err)
	}
	root, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("expected map from parseAny, got %T", v)
	}
	if _, ok := root["n"].(json.Number); !ok {
		t.Fatalf("expected json.Number in parseAny output, got %T", root["n"])
	}

	b = &byteBinder{data: []byte(`{"x":[1,2]}`)}
	if err := b.skipValue(); err != nil {
		t.Fatalf("skipValue failed: %v", err)
	}
	b.skipWhitespace()
	if !b.eof() {
		t.Fatalf("expected skipValue to consume input")
	}

	b = &byteBinder{data: []byte(` true`)}
	if !b.matchLiteral("true") {
		t.Fatalf("expected literal match")
	}
	if b.matchLiteral("true") {
		t.Fatalf("expected second literal match to fail at EOF")
	}

	if !isHexDigit('F') || !isHexDigit('9') || isHexDigit('x') {
		t.Fatalf("unexpected isHexDigit behavior")
	}
}

func TestScanCompositeValueBranching(t *testing.T) {
	r := bufio.NewReader(strings.NewReader(`"a":"x}","b":[1,/* c */2],"c":{"d":3}}ZZ`))
	out, err := scanCompositeValue(r, []byte{'{'}, '}')
	if err != nil {
		t.Fatalf("scanCompositeValue failed: %v", err)
	}
	if !strings.HasSuffix(string(out), `}}`) {
		t.Fatalf("expected composite scanner to stop at closing brace, got %q", string(out))
	}
	next, err := r.ReadByte()
	if err != nil {
		t.Fatalf("expected trailing bytes after scanned value, got %v", err)
	}
	if next != 'Z' {
		t.Fatalf("expected trailing stream byte to remain unread, got %q", next)
	}

	unterminated := bufio.NewReader(strings.NewReader(`"a":1`))
	out, err = scanCompositeValue(unterminated, []byte{'{'}, '}')
	if err != nil {
		t.Fatalf("unexpected error for unterminated composite: %v", err)
	}
	if len(out) == 0 || out[0] != '{' {
		t.Fatalf("unexpected unterminated scan output: %q", string(out))
	}
}

func TestBindWithStagingAndCloneDecodeValue(t *testing.T) {
	type node struct {
		Next  *node
		Map   map[string]int
		Slice []int
		Arr   [2]int
		Any   any
	}

	root := &node{
		Map:   map[string]int{"a": 1},
		Slice: []int{1, 2},
		Arr:   [2]int{3, 4},
		Any:   map[string]any{"k": "v"},
	}
	root.Next = root

	cloned := cloneDecodeValue(reflect.ValueOf(root), make(map[visitKey]reflect.Value))
	if cloned.Pointer() == reflect.ValueOf(root).Pointer() {
		t.Fatalf("expected cloned pointer to differ from source")
	}
	next := cloned.Elem().FieldByName("Next")
	if next.IsNil() || next.Pointer() != cloned.Pointer() {
		t.Fatalf("expected self-cycle to be preserved in cloned structure")
	}

	out := struct {
		S []int
	}{S: []int{1, 2, 3}}
	err := bindWithStaging(&out, func(stage any) error {
		return io.EOF
	})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected staged bind error to propagate, got %v", err)
	}
	if !reflect.DeepEqual(out.S, []int{1, 2, 3}) {
		t.Fatalf("expected destination to remain unchanged on bind failure, got %#v", out.S)
	}

	err = bindWithStaging(&out, func(stage any) error {
		staged := stage.(*struct{ S []int })
		staged.S = []int{9}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected staging success error: %v", err)
	}
	if !reflect.DeepEqual(out.S, []int{9}) {
		t.Fatalf("expected staged assignment to commit, got %#v", out.S)
	}
}
