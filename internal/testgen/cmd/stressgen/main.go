package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/forgemechanic/jsonkit/internal/testgen/stressmodel"
)

func main() {
	var (
		outDir    = flag.String("out", "testdata/stress", "output directory")
		seed      = flag.Int64("seed", 20260216, "deterministic generation seed")
		tiersRaw  = flag.String("tiers", "small,medium,large", "comma-separated tiers: small,medium,large")
		emitJSONC = flag.Bool("jsonc", false, "emit JSONC fixture variants")
		emitJSON5 = flag.Bool("json5", false, "emit JSON5 fixture variants")
	)
	flag.Parse()

	tiers, err := parseTiers(*tiersRaw)
	if err != nil {
		fail(err)
	}

	if err := stressmodel.WriteFixtures(*outDir, stressmodel.FixtureOptions{
		Seed:      *seed,
		Tiers:     tiers,
		EmitJSONC: *emitJSONC,
		EmitJSON5: *emitJSON5,
	}); err != nil {
		fail(err)
	}

	fmt.Printf("wrote stress fixtures to %s\n", *outDir)
}

func parseTiers(raw string) ([]stressmodel.Tier, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []stressmodel.Tier{stressmodel.TierSmall, stressmodel.TierMedium, stressmodel.TierLarge}, nil
	}
	parts := strings.Split(raw, ",")
	out := make([]stressmodel.Tier, 0, len(parts))
	seen := map[stressmodel.Tier]struct{}{}
	for _, part := range parts {
		name := strings.ToLower(strings.TrimSpace(part))
		var tier stressmodel.Tier
		switch name {
		case "small":
			tier = stressmodel.TierSmall
		case "medium":
			tier = stressmodel.TierMedium
		case "large":
			tier = stressmodel.TierLarge
		default:
			return nil, fmt.Errorf("unknown tier %q", part)
		}
		if _, ok := seen[tier]; ok {
			continue
		}
		seen[tier] = struct{}{}
		out = append(out, tier)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no tiers selected")
	}
	return out, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "stressgen:", err)
	os.Exit(1)
}
