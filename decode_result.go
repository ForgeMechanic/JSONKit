package jsonkit

// DecodeResult carries optional metadata from UnmarshalWithOptions.
type DecodeResult struct {
	diagnostics []Diagnostic
	embedded    *EmbeddedMetadata
	profile     ProfileID
	mode        RetentionMode
}

// Diagnostics returns decode diagnostics when diagnostics capture is enabled.
func (r DecodeResult) Diagnostics() []Diagnostic {
	out := make([]Diagnostic, len(r.diagnostics))
	copy(out, r.diagnostics)
	return out
}

// Embedded returns embedded-range metadata when embedded decoding is active.
func (r DecodeResult) Embedded() (EmbeddedMetadata, bool) {
	if r.embedded == nil {
		return EmbeddedMetadata{}, false
	}
	return *r.embedded, true
}

// Profile returns the effective decode profile.
func (r DecodeResult) Profile() ProfileID {
	return r.profile
}

// Mode returns the effective parse retention mode used during decode.
func (r DecodeResult) Mode() RetentionMode {
	return r.mode
}
