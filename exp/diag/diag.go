package diag

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/span"
)

// Severity is part of the experimental JSONKit API.
type Severity uint8

const (
	// SeverityError is an experimental JSONKit constant.
	SeverityError Severity = iota + 1
	// SeverityWarning is an experimental JSONKit constant.
	SeverityWarning
)

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	default:
		return fmt.Sprintf("severity(%d)", uint8(s))
	}
}

// Diagnostic is part of the experimental JSONKit API.
type Diagnostic struct {
	Code     string
	Message  string
	Severity Severity
	Span     span.Span
	Path     string
}

// New is part of the experimental JSONKit API.
func New(code, msg string, sev Severity, sp span.Span) Diagnostic {
	return Diagnostic{
		Code:     code,
		Message:  msg,
		Severity: sev,
		Span:     sp,
	}
}

func (d Diagnostic) String() string {
	base := fmt.Sprintf("%s %s [%d,%d): %s", d.Severity, d.Code, d.Span.Start, d.Span.End, d.Message)
	if d.Path == "" {
		return base
	}
	return base + " path=" + d.Path
}
