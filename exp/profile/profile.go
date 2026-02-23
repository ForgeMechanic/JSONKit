package profile

// FeatureFlag is part of the experimental JSONKit API.
type FeatureFlag uint64

const (
	// FeatureLineComments is an experimental JSONKit constant.
	FeatureLineComments FeatureFlag = 1 << iota
	// FeatureBlockComments is an experimental JSONKit constant.
	FeatureBlockComments
	// FeatureTrailingCommas is an experimental JSONKit constant.
	FeatureTrailingCommas
	// FeatureSingleQuotes is an experimental JSONKit constant.
	FeatureSingleQuotes
	// FeatureUnquotedKeys is an experimental JSONKit constant.
	FeatureUnquotedKeys
)

// ProfileID is part of the experimental JSONKit API.
type ProfileID string

const (
	// ProfileStrict is an experimental JSONKit constant.
	ProfileStrict ProfileID = "strict"
	// ProfileJSONC is an experimental JSONKit constant.
	ProfileJSONC ProfileID = "jsonc"
	// ProfileJSON5 is an experimental JSONKit constant.
	ProfileJSON5 ProfileID = "json5"
)

// Profile is part of the experimental JSONKit API.
type Profile struct {
	ID      ProfileID
	Enabled FeatureFlag
}

func (p Profile) Has(flag FeatureFlag) bool {
	return p.Enabled&flag == flag
}

var builtins = map[ProfileID]Profile{
	ProfileStrict: {
		ID:      ProfileStrict,
		Enabled: 0,
	},
	ProfileJSONC: {
		ID:      ProfileJSONC,
		Enabled: FeatureLineComments | FeatureBlockComments | FeatureTrailingCommas,
	},
	ProfileJSON5: {
		ID: ProfileJSON5,
		Enabled: FeatureLineComments |
			FeatureBlockComments |
			FeatureTrailingCommas |
			FeatureSingleQuotes |
			FeatureUnquotedKeys,
	},
}

// Lookup is part of the experimental JSONKit API.
func Lookup(id ProfileID) (Profile, bool) {
	p, ok := builtins[id]
	return p, ok
}
