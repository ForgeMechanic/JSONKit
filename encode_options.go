package jsonkit

import "github.com/forgemechanic/jsonkit/exp/profile"

// EncodeQuoteStyle controls output quote style for string literals.
type EncodeQuoteStyle uint8

const (
	// EncodeQuoteDouble emits standard JSON double-quoted strings.
	EncodeQuoteDouble EncodeQuoteStyle = iota
	// EncodeQuoteSingle emits JSON5 single-quoted strings where possible.
	EncodeQuoteSingle
	// EncodeQuoteAuto chooses between single and double quoting by escape cost.
	EncodeQuoteAuto
)

// EncodeCommentStyle controls emitted comment style.
type EncodeCommentStyle uint8

const (
	// EncodeCommentNone disables comment emission.
	EncodeCommentNone EncodeCommentStyle = iota
	// EncodeCommentLine emits // comments.
	EncodeCommentLine
	// EncodeCommentBlock emits /* */ comments.
	EncodeCommentBlock
)

// EncodeOption configures MarshalWithOptions and NewEncoderWithOptions.
type EncodeOption func(*encodeConfig)

type encodeConfig struct {
	profileID profile.ProfileID

	escapeHTML     bool
	indentPref     string
	indentVal      string
	validateOutput bool

	quoteStyle     EncodeQuoteStyle
	unquotedKeys   bool
	trailingCommas bool

	leadingComment string
	commentStyle   EncodeCommentStyle

	memberComments     map[string]string
	memberCommentStyle EncodeCommentStyle
}

func defaultEncodeConfig() encodeConfig {
	return encodeConfig{
		profileID:      profile.ProfileStrict,
		escapeHTML:     true,
		validateOutput: false,
		quoteStyle:     EncodeQuoteDouble,
		commentStyle:   EncodeCommentNone,
	}
}

// WithEncodeProfile selects the encode profile preset.
func WithEncodeProfile(id ProfileID) EncodeOption {
	return func(c *encodeConfig) {
		c.profileID = profile.ProfileID(id)
	}
}

// WithEncodeEscapeHTML toggles HTML escaping for string output.
func WithEncodeEscapeHTML(enabled bool) EncodeOption {
	return func(c *encodeConfig) {
		c.escapeHTML = enabled
	}
}

// WithEncodeValidateOutput re-parses encoded output in the selected profile and
// returns an error if invalid.
func WithEncodeValidateOutput(enabled bool) EncodeOption {
	return func(c *encodeConfig) {
		c.validateOutput = enabled
	}
}

// WithEncodeIndent configures pretty-print indentation.
func WithEncodeIndent(prefix, indent string) EncodeOption {
	return func(c *encodeConfig) {
		c.indentPref = prefix
		c.indentVal = indent
	}
}

// WithEncodeStringQuoteStyle selects output string quote style.
func WithEncodeStringQuoteStyle(style EncodeQuoteStyle) EncodeOption {
	return func(c *encodeConfig) {
		c.quoteStyle = style
	}
}

// WithEncodeUnquotedKeys enables JSON5 unquoted member keys when valid.
func WithEncodeUnquotedKeys(enabled bool) EncodeOption {
	return func(c *encodeConfig) {
		c.unquotedKeys = enabled
	}
}

// WithEncodeTrailingCommas enables trailing commas in arrays and objects.
func WithEncodeTrailingCommas(enabled bool) EncodeOption {
	return func(c *encodeConfig) {
		c.trailingCommas = enabled
	}
}

// WithEncodeLeadingComment prepends a document-level comment.
func WithEncodeLeadingComment(text string, style EncodeCommentStyle) EncodeOption {
	return func(c *encodeConfig) {
		c.leadingComment = text
		c.commentStyle = style
	}
}

// WithEncodeMemberComments injects comments before selected object member keys.
func WithEncodeMemberComments(comments map[string]string, style EncodeCommentStyle) EncodeOption {
	cp := make(map[string]string, len(comments))
	for k, v := range comments {
		cp[k] = v
	}
	return func(c *encodeConfig) {
		c.memberComments = cp
		c.memberCommentStyle = style
	}
}
