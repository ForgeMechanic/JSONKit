package jsonkit

import "github.com/forgemechanic/jsonkit/exp/profile"

// DecodeOption configures UnmarshalWithOptions and NewDecoderWithOptions.
type DecodeOption func(*decodeConfig)

// WithDecodeProfile selects the decode profile preset.
func WithDecodeProfile(id ProfileID) DecodeOption {
	return func(c *decodeConfig) {
		c.profileID = profile.ProfileID(id)
	}
}

// WithDecodeEmbeddedBlock decodes a JSON fragment within a host range.
func WithDecodeEmbeddedBlock(block EmbeddedBlock) DecodeOption {
	b := cloneEmbeddedBlock(block)
	return func(c *decodeConfig) {
		c.embeddedBlock = &b
	}
}

// WithDecodeDiagnostics enables diagnostic capture in DecodeResult and
// DecodeError.
func WithDecodeDiagnostics(enabled bool) DecodeOption {
	return func(c *decodeConfig) {
		c.includeDiagnostics = enabled
	}
}

// WithDecodeUseNumber configures interface-number decoding as json.Number.
func WithDecodeUseNumber() DecodeOption {
	return func(c *decodeConfig) {
		c.useNumber = true
	}
}

// WithDecodeDisallowUnknownFields matches encoding/json unknown-field behavior
// when decoding into structs.
func WithDecodeDisallowUnknownFields() DecodeOption {
	return func(c *decodeConfig) {
		c.disallowUnknownFields = true
	}
}

// WithDecodeStrictNativeBinder forces strict-profile decode to run through
// JSONKit's native parse+bind path instead of the stdlib fast path.
//
// This is intended for parity/performance development and benchmarking of the
// native binder track.
func WithDecodeStrictNativeBinder() DecodeOption {
	return func(c *decodeConfig) {
		c.forceStrictNative = true
	}
}
