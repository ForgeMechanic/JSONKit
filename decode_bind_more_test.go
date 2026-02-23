package jsonkit

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/sem"
	"github.com/forgemechanic/jsonkit/exp/span"
)

type byteAlias []byte

func TestBindNumberAndStringBranches(t *testing.T) {
	var num json.Number
	if err := bindNumber(reflect.ValueOf(&num).Elem(), "42", span.New(0, 2)); err != nil {
		t.Fatalf("bindNumber json.Number failed: %v", err)
	}
	if string(num) != "42" {
		t.Fatalf("unexpected json.Number value: %q", num)
	}

	var i8 int8
	if err := bindNumber(reflect.ValueOf(&i8).Elem(), "128", span.New(0, 3)); err == nil {
		t.Fatalf("expected overflow error for int8")
	}

	var u8 uint8
	if err := bindNumber(reflect.ValueOf(&u8).Elem(), "-1", span.New(0, 2)); err == nil {
		t.Fatalf("expected uint parse error for negative value")
	}

	var f float32
	if err := bindNumber(reflect.ValueOf(&f).Elem(), "1e+", span.New(0, 3)); err == nil {
		t.Fatalf("expected float parse error")
	}

	var b bool
	var ute *json.UnmarshalTypeError
	err := bindNumber(reflect.ValueOf(&b).Elem(), "1", span.New(0, 1))
	if !errors.As(err, &ute) {
		t.Fatalf("expected UnmarshalTypeError for bool bindNumber, got %v", err)
	}

	var raw []byte
	if err := bindString(reflect.ValueOf(&raw).Elem(), "SGVsbG8=", span.New(0, 8)); err != nil {
		t.Fatalf("bindString []byte failed: %v", err)
	}
	if string(raw) != "Hello" {
		t.Fatalf("unexpected base64 decode result: %q", string(raw))
	}

	var alias byteAlias
	if err := bindString(reflect.ValueOf(&alias).Elem(), "QQ==", span.New(0, 4)); err != nil {
		t.Fatalf("bindString byte alias failed: %v", err)
	}
	if string(alias) != "A" {
		t.Fatalf("unexpected alias decode result: %q", string(alias))
	}
}

func TestStringTagHelpersAndSemKindStringBranches(t *testing.T) {
	if supportsStringTagBinding(nil) {
		t.Fatalf("nil type should not support string tag binding")
	}
	if !supportsStringTagBinding(reflect.TypeOf(new(int))) {
		t.Fatalf("pointer-to-int should support string tag binding")
	}
	if supportsStringTagBinding(reflect.TypeOf(struct{ A int }{})) {
		t.Fatalf("struct should not support string tag binding")
	}

	var bp bool
	if err := decodeStringTaggedValue(reflect.ValueOf(&bp).Elem(), "false"); err != nil {
		t.Fatalf("bool string-tag decode failed: %v", err)
	}
	if bp {
		t.Fatalf("expected false bool decode")
	}

	var fp float64
	if err := decodeStringTaggedValue(reflect.ValueOf(&fp).Elem(), "1.25"); err != nil {
		t.Fatalf("float string-tag decode failed: %v", err)
	}

	var up uint8
	if err := decodeStringTaggedValue(reflect.ValueOf(&up).Elem(), "256"); err == nil {
		t.Fatalf("expected uint8 overflow error")
	}

	var sp string
	if err := decodeStringTaggedValue(reflect.ValueOf(&sp).Elem(), "plain"); err == nil {
		t.Fatalf("expected quoted-string requirement error")
	}

	if semKindString(sem.KindObject) != "object" ||
		semKindString(sem.KindArray) != "array" ||
		semKindString(sem.KindString) != "string" ||
		semKindString(sem.KindNumber) != "number" ||
		semKindString(sem.KindBool) != "bool" ||
		semKindString(sem.KindNull) != "null" ||
		semKindString(sem.Kind(255)) != "invalid" {
		t.Fatalf("unexpected semKindString mappings")
	}
}
