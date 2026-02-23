package corpus

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/internal/testgen/stressmodel"
)

const (
	CorpusBasic  = "basic"
	CorpusStress = "stress"
	CorpusAll    = "all"
)

type DocumentCase struct {
	Suite string
	Name  string
	Data  []byte
}

type StructCase struct {
	Suite     string
	Name      string
	Data      []byte
	NewTarget func() any
}

type Payload struct {
	Meta  Meta   `json:"meta"`
	Items []Item `json:"items"`
}

type Meta struct {
	Version int    `json:"version"`
	Source  string `json:"source"`
	Region  string `json:"region"`
}

type Item struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Active  bool     `json:"active"`
	Score   float64  `json:"score"`
	Tags    []string `json:"tags"`
	Owner   Owner    `json:"owner"`
	TraceID string   `json:"trace_id"`
}

type Owner struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

var (
	basicValidCases   []DocumentCase
	basicInvalidCases []DocumentCase
	basicStructCases  []StructCase

	stressOnce         sync.Once
	stressBuildErr     error
	stressValidCases   []DocumentCase
	stressInvalidCases []DocumentCase
	stressStructCases  []StructCase
)

func init() {
	small := mustMarshal(makePayload(4))
	medium := mustMarshal(makePayload(128))
	large := mustMarshal(makePayload(2048))

	basicValidCases = []DocumentCase{
		{Suite: CorpusBasic, Name: "small", Data: small},
		{Suite: CorpusBasic, Name: "medium", Data: medium},
		{Suite: CorpusBasic, Name: "large", Data: large},
	}

	basicInvalidCases = []DocumentCase{
		{Suite: CorpusBasic, Name: "small", Data: makeInvalid(small)},
		{Suite: CorpusBasic, Name: "medium", Data: makeInvalid(medium)},
		{Suite: CorpusBasic, Name: "large", Data: makeInvalid(large)},
	}

	basicStructCases = []StructCase{
		{Suite: CorpusBasic, Name: "small", Data: small, NewTarget: func() any { return &Payload{} }},
		{Suite: CorpusBasic, Name: "medium", Data: medium, NewTarget: func() any { return &Payload{} }},
		{Suite: CorpusBasic, Name: "large", Data: large, NewTarget: func() any { return &Payload{} }},
	}
}

func ValidCases(filter string) []DocumentCase {
	switch normalizeCorpusFilter(filter) {
	case CorpusStress:
		ensureStressCases()
		return stressValidCases
	case CorpusAll:
		ensureStressCases()
		out := make([]DocumentCase, 0, len(basicValidCases)+len(stressValidCases))
		out = append(out, basicValidCases...)
		out = append(out, stressValidCases...)
		return out
	default:
		return basicValidCases
	}
}

func InvalidCases(filter string) []DocumentCase {
	switch normalizeCorpusFilter(filter) {
	case CorpusStress:
		ensureStressCases()
		return stressInvalidCases
	case CorpusAll:
		ensureStressCases()
		out := make([]DocumentCase, 0, len(basicInvalidCases)+len(stressInvalidCases))
		out = append(out, basicInvalidCases...)
		out = append(out, stressInvalidCases...)
		return out
	default:
		return basicInvalidCases
	}
}

func StructCases(filter string) []StructCase {
	switch normalizeCorpusFilter(filter) {
	case CorpusStress:
		ensureStressCases()
		return stressStructCases
	case CorpusAll:
		ensureStressCases()
		out := make([]StructCase, 0, len(basicStructCases)+len(stressStructCases))
		out = append(out, basicStructCases...)
		out = append(out, stressStructCases...)
		return out
	default:
		return basicStructCases
	}
}

func normalizeCorpusFilter(raw string) string {
	switch raw {
	case CorpusStress:
		return CorpusStress
	case CorpusAll:
		return CorpusAll
	default:
		return CorpusBasic
	}
}

func ensureStressCases() {
	stressOnce.Do(func() {
		stressValidCases, stressInvalidCases, stressStructCases, stressBuildErr = buildStressCases()
	})
	if stressBuildErr != nil {
		panic(stressBuildErr)
	}
}

func buildStressCases() ([]DocumentCase, []DocumentCase, []StructCase, error) {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		return nil, nil, nil, fmt.Errorf("missing strict profile")
	}

	type tierDef struct {
		name string
		tier stressmodel.Tier
	}
	tiers := []tierDef{
		{name: "small", tier: stressmodel.TierSmall},
		{name: "medium", tier: stressmodel.TierMedium},
		{name: "large", tier: stressmodel.TierLarge},
	}

	valid := make([]DocumentCase, 0, len(tiers))
	invalid := make([]DocumentCase, 0, len(tiers))
	structs := make([]StructCase, 0, len(tiers))
	for i, td := range tiers {
		seed := int64(20260216 + i*101)
		validPayload, err := stressmodel.GenerateArtifact(seed, td.tier, stressmodel.Options{
			Profile: p,
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("generate stress valid %s: %w", td.name, err)
		}

		invalidPayload, err := stressmodel.GenerateArtifact(seed+17, td.tier, stressmodel.Options{
			Profile: p,
			FaultPlan: stressmodel.FaultPlan{
				Faults: []stressmodel.FaultSpec{
					{Kind: stressmodel.FaultTrailingJunk, Occurrence: 0},
				},
			},
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("generate stress invalid %s: %w", td.name, err)
		}

		valid = append(valid, DocumentCase{
			Suite: CorpusStress,
			Name:  td.name,
			Data:  validPayload.JSON,
		})
		invalid = append(invalid, DocumentCase{
			Suite: CorpusStress,
			Name:  td.name,
			Data:  invalidPayload.JSON,
		})

		structs = append(structs, StructCase{
			Suite: CorpusStress,
			Name:  td.name,
			Data:  validPayload.JSON,
			NewTarget: func() any {
				return &stressmodel.Root{}
			},
		})
	}

	return valid, invalid, structs, nil
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func makePayload(n int) Payload {
	items := make([]Item, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, Item{
			ID:     i + 1,
			Name:   "item-" + itoa(i+1),
			Active: i%2 == 0,
			Score:  float64((i%97)+1) / 3.0,
			Tags: []string{
				"alpha",
				"beta",
				"size-" + itoa((i%10)+1),
			},
			Owner: Owner{
				Name:  "owner-" + itoa((i%32)+1),
				Email: "owner" + itoa((i%32)+1) + "@bench.local",
			},
			TraceID: "trace-" + itoa(i+1000),
		})
	}
	return Payload{
		Meta: Meta{
			Version: 1,
			Source:  "jsonbench",
			Region:  "us-central",
		},
		Items: items,
	}
}

func makeInvalid(valid []byte) []byte {
	if len(valid) == 0 {
		return []byte("@")
	}
	out := make([]byte, 0, len(valid))
	out = append(out, valid...)
	out[len(out)-1] = ','
	return out
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
