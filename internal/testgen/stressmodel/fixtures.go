package stressmodel

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

type FixtureOptions struct {
	Seed      int64
	Tiers     []Tier
	EmitJSONC bool
	EmitJSON5 bool
}

func WriteFixtures(dir string, opts FixtureOptions) error {
	if dir == "" {
		return fmt.Errorf("fixture output dir is required")
	}
	if opts.Seed == 0 {
		opts.Seed = 20260216
	}
	if len(opts.Tiers) == 0 {
		opts.Tiers = []Tier{TierSmall, TierMedium, TierLarge}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create fixture dir: %w", err)
	}

	pStrict, err := profileOrError("strict")
	if err != nil {
		return err
	}

	for _, tier := range opts.Tiers {
		base := fmt.Sprintf("root_%s", tier)
		payload, err := GenerateArtifact(opts.Seed, tier, Options{
			Profile: pStrict,
		})
		if err != nil {
			return fmt.Errorf("generate %s: %w", tier, err)
		}
		if err := writeFile(filepath.Join(dir, base+".json"), payload.JSON); err != nil {
			return err
		}
		if opts.EmitJSONC {
			jsonc := renderJSONCVariant(payload.JSON, payload.Metadata.Seed, tier)
			if err := writeFile(filepath.Join(dir, base+".jsonc"), jsonc); err != nil {
				return err
			}
		}
		if opts.EmitJSON5 {
			json5 := renderJSON5Variant(payload.JSON, payload.Metadata.Seed, tier)
			if err := writeFile(filepath.Join(dir, base+".json5"), json5); err != nil {
				return err
			}
		}
	}
	return nil
}

func profileOrError(name string) (profile.Profile, error) {
	var id profile.ProfileID
	switch name {
	case "strict":
		id = profile.ProfileStrict
	case "jsonc":
		id = profile.ProfileJSONC
	case "json5":
		id = profile.ProfileJSON5
	default:
		return profile.Profile{}, fmt.Errorf("unknown profile %q", name)
	}
	p, ok := profile.Lookup(id)
	if !ok {
		return profile.Profile{}, fmt.Errorf("profile %q is unavailable", id)
	}
	return p, nil
}

func writeFile(path string, data []byte) error {
	norm := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if err := os.WriteFile(path, norm, 0o644); err != nil {
		return fmt.Errorf("write fixture %s: %w", path, err)
	}
	return nil
}

func renderJSONCVariant(in []byte, seed int64, tier Tier) []byte {
	header := fmt.Sprintf("// stress fixture seed=%d tier=%s\n", seed, tier)
	out := make([]byte, 0, len(header)+len(in))
	out = append(out, header...)
	out = append(out, in...)
	return out
}

func renderJSON5Variant(in []byte, seed int64, tier Tier) []byte {
	header := fmt.Sprintf("// stress json5 fixture seed=%d tier=%s\n", seed, tier)
	if len(in) == 0 || in[len(in)-1] != '}' {
		out := make([]byte, 0, len(header)+len(in))
		out = append(out, header...)
		out = append(out, in...)
		return out
	}
	// Keep payload semantically identical while exercising a json5-only trailing comma.
	out := make([]byte, 0, len(header)+len(in)+1)
	out = append(out, header...)
	out = append(out, in[:len(in)-1]...)
	if !slices.Equal(in[len(in)-2:], []byte(",}")) {
		out = append(out, ',')
	}
	out = append(out, '}')
	return out
}
