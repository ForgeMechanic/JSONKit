package stressmodel

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func TestWriteFixturesDeterministic(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	opts := FixtureOptions{
		Seed:      5151,
		Tiers:     []Tier{TierSmall},
		EmitJSONC: true,
		EmitJSON5: true,
	}
	if err := WriteFixtures(dir1, opts); err != nil {
		t.Fatalf("WriteFixtures dir1: %v", err)
	}
	if err := WriteFixtures(dir2, opts); err != nil {
		t.Fatalf("WriteFixtures dir2: %v", err)
	}

	files := []string{"root_small.json", "root_small.jsonc", "root_small.json5"}
	for _, name := range files {
		a, err := os.ReadFile(filepath.Join(dir1, name))
		if err != nil {
			t.Fatalf("read dir1/%s: %v", name, err)
		}
		b, err := os.ReadFile(filepath.Join(dir2, name))
		if err != nil {
			t.Fatalf("read dir2/%s: %v", name, err)
		}
		if !bytes.Equal(a, b) {
			t.Fatalf("fixture %s is not deterministic", name)
		}
	}
}

func TestWriteFixturesDialectVariantsParse(t *testing.T) {
	dir := t.TempDir()
	opts := FixtureOptions{
		Seed:      909,
		Tiers:     []Tier{TierSmall},
		EmitJSONC: true,
		EmitJSON5: true,
	}
	if err := WriteFixtures(dir, opts); err != nil {
		t.Fatalf("WriteFixtures error: %v", err)
	}

	jsoncProfile := mustProfileStress(t, profile.ProfileJSONC)
	json5Profile := mustProfileStress(t, profile.ProfileJSON5)

	jsoncBytes, err := os.ReadFile(filepath.Join(dir, "root_small.jsonc"))
	if err != nil {
		t.Fatalf("read jsonc fixture: %v", err)
	}
	jsoncResult := parse.Parse(source.NewBytes("fixture.jsonc", jsoncBytes), jsoncProfile)
	if len(jsoncResult.Diagnostics) != 0 {
		t.Fatalf("unexpected jsonc diagnostics: %d", len(jsoncResult.Diagnostics))
	}

	json5Bytes, err := os.ReadFile(filepath.Join(dir, "root_small.json5"))
	if err != nil {
		t.Fatalf("read json5 fixture: %v", err)
	}
	json5Result := parse.Parse(source.NewBytes("fixture.json5", json5Bytes), json5Profile)
	if len(json5Result.Diagnostics) != 0 {
		t.Fatalf("unexpected json5 diagnostics: %d", len(json5Result.Diagnostics))
	}
}

func TestWriteFixturesRejectsEmptyDir(t *testing.T) {
	err := WriteFixtures("", FixtureOptions{})
	if err == nil {
		t.Fatalf("expected empty-dir error")
	}
}
