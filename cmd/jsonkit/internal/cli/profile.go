package cli

import (
	"path/filepath"
	"strings"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

// ResolveProfile resolves the profile from a flag value and/or filename extension.
// When flagValue is "auto", the extension of filename determines the profile.
func ResolveProfile(flagValue, filename string) profile.ProfileID {
	if flagValue != "auto" {
		return ParseProfile(flagValue)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".json":
		return profile.ProfileStrict
	case ".jsonc":
		return profile.ProfileJSONC
	case ".json5":
		return profile.ProfileJSON5
	default:
		return profile.ProfileJSONC
	}
}

// ParseProfile parses a profile name string into a ProfileID.
func ParseProfile(s string) profile.ProfileID {
	switch strings.ToLower(s) {
	case "strict", "json":
		return profile.ProfileStrict
	case "jsonc":
		return profile.ProfileJSONC
	case "json5":
		return profile.ProfileJSON5
	default:
		return profile.ProfileJSONC
	}
}
