package formatter

import (
	"fmt"
	"os"
	"testing"

	"github.com/forgemechanic/jsonkit/internal/testgolden"
)

func TestMain(m *testing.M) {
	if _, err := testgolden.EnsureCRLFVariants(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to prepare CRLF golden variants: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
