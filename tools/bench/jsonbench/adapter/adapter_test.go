package adapter

import (
	"errors"
	"testing"
)

func TestStrictValidateRejectsTrailingAndMultiValueInputs(t *testing.T) {
	t.Parallel()

	valid := []byte(`{"ok":[1,2,3],"s":"x"}`)
	invalid := [][]byte{
		[]byte(`{"ok":1} trailing`),
		[]byte(`{"a":1} {"b":2}`),
		[]byte(`{"a":1},`),
	}

	for _, a := range Default() {
		a := a
		t.Run(a.Name(), func(t *testing.T) {
			t.Parallel()

			if err := a.Validate(ProfileStrict, valid); err != nil {
				if errors.Is(err, ErrNotSupported) {
					t.Skipf("adapter %q does not support strict validate", a.Name())
				}
				t.Fatalf("Validate(valid) error: %v", err)
			}

			for _, in := range invalid {
				err := a.Validate(ProfileStrict, in)
				if errors.Is(err, ErrNotSupported) {
					t.Skipf("adapter %q does not support strict validate", a.Name())
				}
				if !errors.Is(err, ErrRejected) {
					if err == nil {
						t.Fatalf("expected ErrRejected, got nil for input %q", in)
					}
					t.Fatalf("expected ErrRejected, got %v for input %q", err, in)
				}
			}
		})
	}
}
