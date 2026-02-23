package cli

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

func TestResolveProfile(t *testing.T) {
	cases := []struct {
		name     string
		flag     string
		filename string
		want     profile.ProfileID
	}{
		{name: "explicit strict", flag: "strict", filename: "x.jsonc", want: profile.ProfileStrict},
		{name: "explicit json", flag: "json", filename: "x.json5", want: profile.ProfileStrict},
		{name: "explicit json5", flag: "json5", filename: "x.json", want: profile.ProfileJSON5},
		{name: "auto json", flag: "auto", filename: "x.json", want: profile.ProfileStrict},
		{name: "auto jsonc", flag: "auto", filename: "x.jsonc", want: profile.ProfileJSONC},
		{name: "auto json5", flag: "auto", filename: "x.json5", want: profile.ProfileJSON5},
		{name: "auto fallback", flag: "auto", filename: "x.unknown", want: profile.ProfileJSONC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveProfile(tc.flag, tc.filename)
			if got != tc.want {
				t.Fatalf("ResolveProfile(%q, %q)=%q, want %q", tc.flag, tc.filename, got, tc.want)
			}
		})
	}
}

func TestParseProfile(t *testing.T) {
	cases := []struct {
		in   string
		want profile.ProfileID
	}{
		{in: "strict", want: profile.ProfileStrict},
		{in: "json", want: profile.ProfileStrict},
		{in: "jsonc", want: profile.ProfileJSONC},
		{in: "json5", want: profile.ProfileJSON5},
		{in: "JSON5", want: profile.ProfileJSON5},
		{in: "unknown", want: profile.ProfileJSONC},
	}

	for _, tc := range cases {
		got := ParseProfile(tc.in)
		if got != tc.want {
			t.Fatalf("ParseProfile(%q)=%q, want %q", tc.in, got, tc.want)
		}
	}
}
