package corpus

import "testing"

func TestCorpusAllIncludesBasicAndStressSuites(t *testing.T) {
	t.Parallel()

	checkMixedSuites := func(name string, suites []string) {
		t.Helper()
		hasBasic := false
		hasStress := false
		for _, suite := range suites {
			switch suite {
			case CorpusBasic:
				hasBasic = true
			case CorpusStress:
				hasStress = true
			}
		}
		if !hasBasic || !hasStress {
			t.Fatalf("%s missing suite(s): basic=%v stress=%v", name, hasBasic, hasStress)
		}
	}

	valid := ValidCases(CorpusAll)
	if len(valid) != 6 {
		t.Fatalf("ValidCases(CorpusAll) len=%d, want 6", len(valid))
	}
	validSuites := make([]string, 0, len(valid))
	for _, c := range valid {
		validSuites = append(validSuites, c.Suite)
	}
	checkMixedSuites("valid", validSuites)

	invalid := InvalidCases(CorpusAll)
	if len(invalid) != 6 {
		t.Fatalf("InvalidCases(CorpusAll) len=%d, want 6", len(invalid))
	}
	invalidSuites := make([]string, 0, len(invalid))
	for _, c := range invalid {
		invalidSuites = append(invalidSuites, c.Suite)
	}
	checkMixedSuites("invalid", invalidSuites)

	structs := StructCases(CorpusAll)
	if len(structs) != 6 {
		t.Fatalf("StructCases(CorpusAll) len=%d, want 6", len(structs))
	}
	structSuites := make([]string, 0, len(structs))
	for _, c := range structs {
		structSuites = append(structSuites, c.Suite)
		if c.NewTarget == nil {
			t.Fatalf("StructCases(CorpusAll) has nil NewTarget for %s/%s", c.Suite, c.Name)
		}
	}
	checkMixedSuites("struct", structSuites)
}
