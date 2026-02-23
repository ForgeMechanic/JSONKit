package stressmodel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

func TestStressRoundTripSemanticEquivalence(t *testing.T) {
	tiers := []Tier{TierSmall, TierMedium, TierLarge}
	if testing.Short() {
		tiers = []Tier{TierSmall, TierMedium}
	}
	opts := Options{Profile: mustProfileStress(t, profile.ProfileStrict)}
	for _, tier := range tiers {
		t.Run(string(tier), func(t *testing.T) {
			artifact, err := GenerateArtifact(20260216, tier, opts)
			if err != nil {
				t.Fatalf("GenerateArtifact error: %v", err)
			}

			var decoded Root
			if err := json.Unmarshal(artifact.JSON, &decoded); err != nil {
				t.Fatalf("decode generated root: %v", err)
			}
			reencoded, err := json.Marshal(decoded)
			if err != nil {
				t.Fatalf("re-encode generated root: %v", err)
			}

			origCanonical, err := canonicalJSON(artifact.JSON)
			if err != nil {
				t.Fatalf("canonicalize original: %v", err)
			}
			roundCanonical, err := canonicalJSON(reencoded)
			if err != nil {
				t.Fatalf("canonicalize roundtrip: %v", err)
			}
			if !reflect.DeepEqual(origCanonical, roundCanonical) {
				t.Fatalf("semantic roundtrip mismatch for %s", tier)
			}

			if !hasNilProjectPointer(decoded.ProjectFanoutPtr) {
				t.Fatalf("expected nil entries in ProjectFanoutPtr for %s", tier)
			}
			if !hasCredentialKinds(decoded.Users) {
				t.Fatalf("expected both credential variants in %s", tier)
			}
			if !hasLocalizedKinds(decoded.Users) {
				t.Fatalf("expected both LocalizedString forms in %s", tier)
			}
		})
	}
}

func BenchmarkStressDecodeRoot(b *testing.B) {
	tiers := []Tier{TierSmall, TierMedium, TierLarge}
	if testing.Short() {
		tiers = []Tier{TierSmall, TierMedium}
	}
	opts := Options{Profile: mustProfileBench()}
	for _, tier := range tiers {
		artifact, err := GenerateArtifact(20260216, tier, opts)
		if err != nil {
			b.Fatalf("GenerateArtifact %s: %v", tier, err)
		}
		data := artifact.JSON
		b.Run(string(tier), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var out Root
				if err := json.Unmarshal(data, &out); err != nil {
					b.Fatalf("decode root: %v", err)
				}
			}
		})
	}
}

func BenchmarkStressEncodeRoot(b *testing.B) {
	tiers := []Tier{TierSmall, TierMedium, TierLarge}
	if testing.Short() {
		tiers = []Tier{TierSmall, TierMedium}
	}
	opts := Options{Profile: mustProfileBench()}
	for _, tier := range tiers {
		artifact, err := GenerateArtifact(20260216, tier, opts)
		if err != nil {
			b.Fatalf("GenerateArtifact %s: %v", tier, err)
		}
		var root Root
		if err := json.Unmarshal(artifact.JSON, &root); err != nil {
			b.Fatalf("decode setup %s: %v", tier, err)
		}
		b.Run(string(tier), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				out, err := json.Marshal(root)
				if err != nil {
					b.Fatalf("encode root: %v", err)
				}
				if len(out) == 0 {
					b.Fatalf("empty encode output")
				}
			}
		})
	}
}

func canonicalJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func hasNilProjectPointer(f map[string][]map[string]*Project) bool {
	for _, rows := range f {
		for _, row := range rows {
			for _, v := range row {
				if v == nil {
					return true
				}
			}
		}
	}
	return false
}

func hasCredentialKinds(users []User) bool {
	hasPassword := false
	hasOAuth := false
	for _, u := range users {
		switch u.Credential.Kind {
		case CredentialPassword:
			hasPassword = true
		case CredentialOAuth:
			hasOAuth = true
		}
	}
	return hasPassword && hasOAuth
}

func hasLocalizedKinds(users []User) bool {
	hasSingle := false
	hasMap := false
	for _, u := range users {
		if u.Name.IsSingle() {
			hasSingle = true
		} else {
			hasMap = true
		}
	}
	return hasSingle && hasMap
}

func mustProfileBench() profile.Profile {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		panic(fmt.Sprintf("missing profile %q", profile.ProfileStrict))
	}
	return p
}
