package profile

import "testing"

func TestLookupStrict(t *testing.T) {
	p, ok := Lookup(ProfileStrict)
	if !ok {
		t.Fatalf("expected strict profile")
	}
	if p.ID != ProfileStrict {
		t.Fatalf("unexpected profile id: %q", p.ID)
	}
	if p.Enabled != 0 {
		t.Fatalf("strict should have no enabled features")
	}
}

func TestJSONCFlags(t *testing.T) {
	p, ok := Lookup(ProfileJSONC)
	if !ok {
		t.Fatalf("expected jsonc profile")
	}
	if !p.Has(FeatureLineComments) || !p.Has(FeatureBlockComments) || !p.Has(FeatureTrailingCommas) {
		t.Fatalf("jsonc should enable comments and trailing commas")
	}
	if p.Has(FeatureSingleQuotes) || p.Has(FeatureUnquotedKeys) {
		t.Fatalf("jsonc should not enable json5-only features")
	}
}

func TestJSON5Flags(t *testing.T) {
	p, ok := Lookup(ProfileJSON5)
	if !ok {
		t.Fatalf("expected json5 profile")
	}
	if !p.Has(FeatureLineComments) ||
		!p.Has(FeatureBlockComments) ||
		!p.Has(FeatureTrailingCommas) ||
		!p.Has(FeatureSingleQuotes) ||
		!p.Has(FeatureUnquotedKeys) {
		t.Fatalf("json5 should enable all currently declared feature flags")
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup(ProfileID("unknown")); ok {
		t.Fatalf("unexpected lookup success for unknown profile")
	}
}
