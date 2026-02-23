package diag

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestNewDiagnostic(t *testing.T) {
	sp := span.New(2, 9)
	d := New("E100", "bad token", SeverityError, sp)
	if d.Code != "E100" {
		t.Fatalf("unexpected code: %q", d.Code)
	}
	if d.Message != "bad token" {
		t.Fatalf("unexpected message: %q", d.Message)
	}
	if d.Severity != SeverityError {
		t.Fatalf("unexpected severity: %v", d.Severity)
	}
	if d.Span != sp {
		t.Fatalf("unexpected span: %+v", d.Span)
	}
}

func TestDiagnosticStringDeterministic(t *testing.T) {
	d := New("E200", "something broke", SeverityWarning, span.New(10, 20))
	d.Path = "/items/0"
	got := d.String()
	want := "warning E200 [10,20): something broke path=/items/0"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUnknownSeverityString(t *testing.T) {
	if Severity(99).String() != "severity(99)" {
		t.Fatalf("unexpected string for unknown severity")
	}
}

func TestDiagnosticStringWithoutPath(t *testing.T) {
	d := New("E201", "plain message", SeverityError, span.New(1, 2))
	got := d.String()
	want := "error E201 [1,2): plain message"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
