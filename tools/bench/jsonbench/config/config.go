package config

import (
	"os"
	"strings"

	"github.com/forgemechanic/jsonkit/tools/bench/jsonbench/adapter"
)

const (
	envAdapters = "JSON_BENCH_ADAPTERS"
	envProfiles = "JSON_BENCH_PROFILE"
	envSizes    = "JSON_BENCH_SIZES"
	envCorpus   = "JSON_BENCH_CORPUS"
)

type Settings struct {
	AdapterFilter string
	CorpusFilter  string
	Profiles      []adapter.Profile
	sizes         map[string]struct{}
}

func Load() Settings {
	return Settings{
		AdapterFilter: strings.TrimSpace(os.Getenv(envAdapters)),
		CorpusFilter:  parseCorpusFilter(os.Getenv(envCorpus)),
		Profiles:      parseProfiles(os.Getenv(envProfiles)),
		sizes:         parseSizes(os.Getenv(envSizes)),
	}
}

func (s Settings) IncludeSize(name string) bool {
	if len(s.sizes) == 0 {
		return true
	}
	_, ok := s.sizes[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

func parseProfiles(raw string) []adapter.Profile {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" || raw == "strict" {
		return []adapter.Profile{adapter.ProfileStrict}
	}
	if raw == "all" {
		return []adapter.Profile{adapter.ProfileStrict, adapter.ProfileExtended}
	}

	out := make([]adapter.Profile, 0, 2)
	seen := map[adapter.Profile]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		var p adapter.Profile
		switch part {
		case "strict":
			p = adapter.ProfileStrict
		case "extended":
			p = adapter.ProfileExtended
		default:
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if len(out) == 0 {
		return []adapter.Profile{adapter.ProfileStrict}
	}
	return out
}

func parseSizes(raw string) map[string]struct{} {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" || raw == "all" {
		return map[string]struct{}{}
	}
	out := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(strings.ToLower(part))
		switch name {
		case "small", "medium", "large":
			out[name] = struct{}{}
		}
	}
	return out
}

func parseCorpusFilter(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	switch raw {
	case "stress":
		return "stress"
	case "all":
		return "all"
	default:
		return "basic"
	}
}
