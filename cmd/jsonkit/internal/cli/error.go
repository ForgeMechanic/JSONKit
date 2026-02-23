package cli

import (
	"fmt"
	"os"
)

// Exit codes for the jsonkit CLI.
const (
	ExitSuccess         = 0
	ExitValidationError = 1
	ExitUsageError      = 2
	ExitInternalError   = 3
)

// ExitError is an error type that carries a process exit code.
// When Execute returns an ExitError, main should exit with the given code
// without printing the error message (it was already printed by the command).
type ExitError struct {
	Code    int
	Message string
}

func (e *ExitError) Error() string {
	return e.Message
}

// NewExitError creates an ExitError with the given code and message.
func NewExitError(code int, format string, args ...interface{}) *ExitError {
	return &ExitError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// ExitWithError prints an error message to stderr and exits with the given code.
func ExitWithError(code int, format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "jsonkit: error: "+format+"\n", args...)
	os.Exit(code)
}
