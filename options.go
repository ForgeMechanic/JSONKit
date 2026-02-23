package jsonkit

import (
	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
)

// Option configures Parse behavior.
type Option func(*config)

type config struct {
	profileID     profile.ProfileID
	embeddedBlock *EmbeddedBlock
	retentionMode expparse.RetentionMode
}

func defaultConfig() config {
	return config{
		profileID:     profile.ProfileStrict,
		retentionMode: expparse.RetentionFullCST,
	}
}

// WithProfile selects the parse profile preset.
func WithProfile(id ProfileID) Option {
	return func(c *config) {
		c.profileID = profile.ProfileID(id)
	}
}

// WithRetentionMode selects parse artifact retention level.
func WithRetentionMode(mode RetentionMode) Option {
	return func(c *config) {
		c.retentionMode = expparse.RetentionMode(mode)
	}
}
