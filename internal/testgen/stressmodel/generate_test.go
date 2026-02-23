package stressmodel

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func mustProfileStress(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func TestGenerateRootDeterministic(t *testing.T) {
	opts := Options{Profile: mustProfileStress(t, profile.ProfileStrict)}

	r1, m1, err := GenerateRoot(42, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateRoot error: %v", err)
	}
	r2, m2, err := GenerateRoot(42, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateRoot error: %v", err)
	}
	if !reflect.DeepEqual(r1, r2) {
		t.Fatalf("root generation must be deterministic")
	}
	if !reflect.DeepEqual(m1, m2) {
		t.Fatalf("metadata must be deterministic")
	}
}

func TestGenerateRootTierSizes(t *testing.T) {
	opts := Options{Profile: mustProfileStress(t, profile.ProfileStrict)}

	small, smeta, err := GenerateRoot(1, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateRoot small error: %v", err)
	}
	medium, mmeta, err := GenerateRoot(1, TierMedium, opts)
	if err != nil {
		t.Fatalf("GenerateRoot medium error: %v", err)
	}

	if len(small.Users) != smeta.Summary.UserCount || len(medium.Users) != mmeta.Summary.UserCount {
		t.Fatalf("summary user count mismatch")
	}
	if len(small.Projects) >= len(medium.Projects) {
		t.Fatalf("expected medium projects > small projects")
	}
	if len(small.Users) >= len(medium.Users) {
		t.Fatalf("expected medium users > small users")
	}
}

func TestGenerateRootFanoutPtrContainsNil(t *testing.T) {
	opts := Options{
		Profile:        mustProfileStress(t, profile.ProfileStrict),
		FanoutEnvCount: 3,
	}
	root, _, err := GenerateRoot(55, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateRoot error: %v", err)
	}
	if len(root.ProjectFanout) == 0 || len(root.ProjectFanoutPtr) == 0 {
		t.Fatalf("expected fanout fields to be populated")
	}

	foundNil := false
	for _, rows := range root.ProjectFanoutPtr {
		for _, row := range rows {
			for _, v := range row {
				if v == nil {
					foundNil = true
					break
				}
			}
		}
	}
	if !foundNil {
		t.Fatalf("expected nil entries in ProjectFanoutPtr")
	}
}

func TestGenerateRootIncludesUnionAndLocalizedVariants(t *testing.T) {
	opts := Options{Profile: mustProfileStress(t, profile.ProfileStrict)}
	root, _, err := GenerateRoot(77, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateRoot error: %v", err)
	}

	hasSingle := false
	hasMap := false
	hasPassword := false
	hasOAuth := false
	for _, u := range root.Users {
		if u.Name.IsSingle() {
			hasSingle = true
		} else {
			hasMap = true
		}
		switch u.Credential.Kind {
		case CredentialPassword:
			hasPassword = true
		case CredentialOAuth:
			hasOAuth = true
		}
	}
	if !hasSingle || !hasMap {
		t.Fatalf("expected both LocalizedString forms in users")
	}
	if !hasPassword || !hasOAuth {
		t.Fatalf("expected both credential branches in users")
	}
}

func TestGenerateArtifactFaultPlanDeterministicAndRecoverable(t *testing.T) {
	opts := Options{
		Profile: mustProfileStress(t, profile.ProfileStrict),
		FaultPlan: FaultPlan{
			Faults: []FaultSpec{
				{Kind: FaultTrailingJunk, Occurrence: 0},
				{Kind: FaultMissingComma, Occurrence: 0},
			},
		},
	}
	a1, err := GenerateArtifact(9090, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateArtifact error: %v", err)
	}
	a2, err := GenerateArtifact(9090, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateArtifact error: %v", err)
	}
	if !bytes.Equal(a1.JSON, a2.JSON) {
		t.Fatalf("faulted artifact bytes must be deterministic")
	}
	if !reflect.DeepEqual(a1.Metadata.Faults, a2.Metadata.Faults) {
		t.Fatalf("fault metadata must be deterministic")
	}

	applied := 0
	for _, f := range a1.Metadata.Faults {
		if f.Applied {
			applied++
		}
	}
	if applied == 0 {
		t.Fatalf("expected at least one applied fault")
	}

	r := parse.Parse(source.NewBytes("stress-fault.json", a1.JSON), opts.Profile)
	if len(r.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics for faulted stress artifact")
	}
	if r.Tree.Root() == cst.NoNode {
		t.Fatalf("expected partial CST root")
	}
}

func TestGenerateArtifactIncludesEscapedContent(t *testing.T) {
	opts := Options{Profile: mustProfileStress(t, profile.ProfileStrict)}
	a, err := GenerateArtifact(222, TierSmall, opts)
	if err != nil {
		t.Fatalf("GenerateArtifact error: %v", err)
	}
	if !bytes.Contains(a.JSON, []byte(`\\n`)) && !bytes.Contains(a.JSON, []byte(`\\t`)) {
		t.Fatalf("expected escaped string sequences in generated JSON")
	}
	if !bytes.Contains(a.JSON, []byte(`unicode-`)) {
		t.Fatalf("expected unicode-tagged content in generated JSON")
	}
}

func TestGenerateRootUnknownTier(t *testing.T) {
	_, _, err := GenerateRoot(1, Tier("xlarge"), Options{Profile: mustProfileStress(t, profile.ProfileStrict)})
	if err == nil {
		t.Fatalf("expected unknown tier error")
	}
}
