package jsonkit

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"

	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/sem"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
)

// Decoder provides stream-style decode similar to encoding/json.Decoder.
type Decoder struct {
	r   io.Reader
	cfg decodeConfig
	br  *bufio.Reader
}

type decodeConfig struct {
	profileID             profile.ProfileID
	embeddedBlock         *EmbeddedBlock
	includeDiagnostics    bool
	useNumber             bool
	disallowUnknownFields bool
	forceStrictNative     bool
}

func defaultDecodeConfig() decodeConfig {
	return decodeConfig{
		profileID: profile.ProfileStrict,
	}
}

// Unmarshal decodes strict JSON into v.
func Unmarshal(data []byte, v any) error {
	_, err := decodeBytes(data, v, defaultDecodeConfig())
	return err
}

// UnmarshalWithOptions decodes input with profile/options and returns metadata.
func UnmarshalWithOptions(data []byte, v any, opts ...DecodeOption) (DecodeResult, error) {
	cfg := defaultDecodeConfig()
	cfg.includeDiagnostics = true
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	return decodeBytes(data, v, cfg)
}

// Valid reports whether data is valid strict JSON.
func Valid(data []byte) bool {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		return false
	}
	src := expsource.NewBytes("valid.json", data)
	pr := expparse.ParseWithOptions(src, expparse.Options{
		Profile:       p,
		RetentionMode: expparse.RetentionValidateOnly,
	})
	return !hasErrorDiagnostic(pr.Diagnostics)
}

// NewDecoder creates a stream decoder with strict defaults.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		r:   r,
		cfg: defaultDecodeConfig(),
	}
}

// NewDecoderWithOptions creates a stream decoder with explicit options.
func NewDecoderWithOptions(r io.Reader, opts ...DecodeOption) *Decoder {
	cfg := defaultDecodeConfig()
	cfg.includeDiagnostics = true
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	return &Decoder{
		r:   r,
		cfg: cfg,
	}
}

// Decode reads and decodes one JSON value into v.
func (d *Decoder) Decode(v any) error {
	if d == nil || d.r == nil {
		return io.EOF
	}
	if d.br == nil {
		d.br = bufio.NewReader(d.r)
	}
	data, err := readNextStreamValue(d.br, d.cfg.profileID)
	if err != nil {
		return err
	}
	_, err = decodeBytes(data, v, d.cfg)
	return err
}

// UseNumber decodes numbers into json.Number for interface targets.
func (d *Decoder) UseNumber() {
	if d == nil {
		return
	}
	d.cfg.useNumber = true
}

// DisallowUnknownFields rejects unknown object fields for struct targets.
func (d *Decoder) DisallowUnknownFields() {
	if d == nil {
		return
	}
	d.cfg.disallowUnknownFields = true
}

func decodeBytes(data []byte, out any, cfg decodeConfig) (DecodeResult, error) {
	if err := validateUnmarshalTarget(out); err != nil {
		return DecodeResult{}, err
	}

	res := DecodeResult{
		profile: ProfileID(cfg.profileID),
		mode:    RetentionMode(expparse.RetentionFullCST),
	}
	if canUseRawStdlibDecode(cfg) {
		if err := decodeRawJSON(data, out, cfg); err != nil {
			return res, err
		}
		return res, nil
	}

	p, ok := profile.Lookup(cfg.profileID)
	if !ok {
		return DecodeResult{}, fmt.Errorf("jsonkit decode: unknown profile %q", cfg.profileID)
	}

	if cfg.forceStrictNative && cfg.profileID == profile.ProfileStrict && cfg.embeddedBlock == nil && !cfg.includeDiagnostics {
		outType := reflect.TypeOf(out).Elem()
		if outType.Kind() == reflect.Interface {
			if err := decodeRawJSON(data, out, cfg); err != nil {
				return res, err
			}
			return res, nil
		}
		if !typeIsNativeBindable(outType) {
			if err := decodeRawJSON(data, out, cfg); err != nil {
				return res, err
			}
			return res, nil
		}
		res.mode = RetentionMode(expparse.RetentionStructural)
		if err := bindWithStaging(out, func(stage any) error {
			return bindBytesRoot(stage, data, cfg)
		}); err != nil {
			if !errors.Is(err, errUnsupportedBinding) {
				return res, err
			}
			if err := decodeRawJSON(data, out, cfg); err != nil {
				return res, err
			}
		}
		return res, nil
	}

	src := expsource.NewBytes("decode.json", data)
	parseMode := expparse.RetentionFullCST
	if cfg.forceStrictNative && cfg.profileID == profile.ProfileStrict && cfg.embeddedBlock == nil {
		parseMode = expparse.RetentionStructural
	}
	parseOpts := expparse.Options{
		Profile:       p,
		RetentionMode: parseMode,
	}
	if cfg.embeddedBlock != nil {
		parseOpts.EmbeddedBlock = mapEmbeddedBlock(*cfg.embeddedBlock)
	}
	pr := expparse.ParseWithOptions(src, parseOpts)
	res.mode = RetentionMode(pr.Mode)
	if pr.Embedded != nil {
		em := mapEmbeddedMetadata(*pr.Embedded)
		res.embedded = &em
	}

	if cfg.includeDiagnostics && len(pr.Diagnostics) > 0 {
		res.diagnostics = append([]Diagnostic(nil), pr.Diagnostics...)
	}
	if hasErrorDiagnostic(pr.Diagnostics) {
		err := syntaxErrorFromData(data, pr.Diagnostics, ProfileID(cfg.profileID))
		return res, wrapDecodeError(err, res)
	}

	if cfg.forceStrictNative && cfg.profileID == profile.ProfileStrict && cfg.embeddedBlock == nil {
		if err := bindWithStaging(out, func(stage any) error {
			return bindTokensRoot(stage, pr.Tree.Tokens(), data, cfg)
		}); err != nil {
			if !errors.Is(err, errUnsupportedBinding) {
				return res, wrapDecodeError(err, res)
			}
			if err := decodeRawJSON(data, out, cfg); err != nil {
				return res, wrapDecodeError(err, res)
			}
		}
		return res, nil
	}

	semSrc := expsource.Source(src)
	if pr.Embedded != nil && (cfg.embeddedBlock == nil || !cfg.embeddedBlock.UseHostOffsets) {
		if bounded, err := expsource.NewBounded(src, pr.Embedded.EffectiveStart, pr.Embedded.EffectiveEnd); err == nil {
			semSrc = bounded
		}
	}

	projected := sem.ProjectWithOptions(semSrc, pr.Tree, sem.ProjectOptions{
		IncludePaths:       false,
		IncludeDiagnostics: false,
	})

	if err := bindSemanticValue(out, projected.Root, cfg); err != nil {
		if !errors.Is(err, errUnsupportedBinding) {
			return res, wrapDecodeError(err, res)
		}
		anyValue, convErr := semanticValueToAny(projected.Root, cfg.useNumber)
		if convErr != nil {
			return res, wrapDecodeError(convErr, res)
		}
		if fallbackErr := assignWithStdJSON(anyValue, out, cfg); fallbackErr != nil {
			return res, wrapDecodeError(fallbackErr, res)
		}
	}

	return res, nil
}

func canUseRawStdlibDecode(cfg decodeConfig) bool {
	if cfg.forceStrictNative {
		return false
	}
	if cfg.profileID != profile.ProfileStrict {
		return false
	}
	if cfg.embeddedBlock != nil {
		return false
	}
	return !cfg.includeDiagnostics
}

func decodeRawJSON(data []byte, out any, cfg decodeConfig) error {
	if !cfg.useNumber && !cfg.disallowUnknownFields {
		return json.Unmarshal(data, out)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	if cfg.useNumber {
		dec.UseNumber()
	}
	if cfg.disallowUnknownFields {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(out); err != nil {
		return err
	}

	if hasTrailingNonSpace(data, dec.InputOffset()) {
		return syntaxErrorFromData(data, nil, ProfileID(cfg.profileID))
	}
	return nil
}

func hasTrailingNonSpace(data []byte, offset int64) bool {
	if offset < 0 {
		offset = 0
	}
	for i := offset; i < int64(len(data)); i++ {
		switch data[i] {
		case ' ', '\n', '\r', '\t':
			continue
		default:
			return true
		}
	}
	return false
}

func assignWithStdJSON(v any, out any, cfg decodeConfig) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if cfg.useNumber {
		dec.UseNumber()
	}
	if cfg.disallowUnknownFields {
		dec.DisallowUnknownFields()
	}
	return dec.Decode(out)
}

func semanticValueToAny(v sem.Value, useNumber bool) (any, error) {
	switch v.Kind {
	case sem.KindObject:
		out := make(map[string]any, len(v.Object))
		for _, m := range v.Object {
			mv, err := semanticValueToAny(m.Value, useNumber)
			if err != nil {
				return nil, err
			}
			out[m.Key] = mv
		}
		return out, nil
	case sem.KindArray:
		out := make([]any, 0, len(v.Array))
		for _, item := range v.Array {
			iv, err := semanticValueToAny(item, useNumber)
			if err != nil {
				return nil, err
			}
			out = append(out, iv)
		}
		return out, nil
	case sem.KindString:
		return v.String, nil
	case sem.KindNumber:
		if useNumber {
			return json.Number(v.Number), nil
		}
		f, err := strconv.ParseFloat(v.Number, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", v.Number)
		}
		return f, nil
	case sem.KindBool:
		return v.Bool, nil
	case sem.KindNull:
		return nil, nil
	default:
		return nil, fmt.Errorf("invalid semantic value kind %d", v.Kind)
	}
}

func hasErrorDiagnostic(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

func syntaxErrorFromDiagnostics(diags []Diagnostic) error {
	firstDiag, ok := firstErrorDiagnostic(diags)
	var firstMsg string
	if ok {
		firstMsg = firstDiag.Message
	}
	if firstMsg == "" {
		firstMsg = "invalid JSON"
	}
	if !ok {
		return fmt.Errorf("%s", firstMsg)
	}
	// Diagnostics use zero-based spans; report offset using 1-based byte index.
	return fmt.Errorf("%s (at byte offset %d)", firstMsg, firstDiag.Span.Start+1)
}

func syntaxErrorFromData(data []byte, diags []Diagnostic, profileID ProfileID) error {
	// For non-strict profiles, diagnostics are the source of truth: stdlib would
	// fail on allowed JSONC/JSON5 tokens and report misleading offsets.
	if profileID != ProfileStrict {
		return syntaxErrorFromDiagnostics(diags)
	}

	// Strict profile keeps stdlib compatibility where possible.
	var probe any
	err := json.Unmarshal(data, &probe)
	if err != nil {
		return err
	}

	return syntaxErrorFromDiagnostics(diags)
}

func firstErrorDiagnostic(diags []Diagnostic) (Diagnostic, bool) {
	for _, d := range diags {
		if d.Severity == SeverityError {
			return d, true
		}
	}
	return Diagnostic{}, false
}

func validateUnmarshalTarget(v any) error {
	if v == nil {
		return &json.InvalidUnmarshalError{Type: nil}
	}
	t := reflect.TypeOf(v)
	if t.Kind() != reflect.Pointer {
		return &json.InvalidUnmarshalError{Type: t}
	}
	if reflect.ValueOf(v).IsNil() {
		return &json.InvalidUnmarshalError{Type: t}
	}
	return nil
}

func readNextStreamValue(r *bufio.Reader, profileID profile.ProfileID) ([]byte, error) {
	p, ok := profile.Lookup(profileID)
	if !ok {
		p, _ = profile.Lookup(profile.ProfileStrict)
	}
	allowLineComments := p.Has(profile.FeatureLineComments)
	allowBlockComments := p.Has(profile.FeatureBlockComments)

	first, err := readFirstValueByte(r, allowLineComments, allowBlockComments)
	if err != nil {
		return nil, err
	}

	out := make([]byte, 0, 256)
	out = append(out, first)
	switch first {
	case '{':
		return scanCompositeValue(r, out, '}')
	case '[':
		return scanCompositeValue(r, out, ']')
	case '"', '\'':
		return scanQuotedScalar(r, out, first)
	case 't':
		return scanLiteralValue(r, out, "rue")
	case 'f':
		return scanLiteralValue(r, out, "alse")
	case 'n':
		return scanLiteralValue(r, out, "ull")
	default:
		if isNumberStart(first) {
			return scanNumberValue(r, out)
		}
		return out, nil
	}
}

func readFirstValueByte(r *bufio.Reader, allowLineComments, allowBlockComments bool) (byte, error) {
	for {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		if isJSONSpace(b) {
			continue
		}
		if b != '/' || (!allowLineComments && !allowBlockComments) {
			return b, nil
		}

		next, err := r.Peek(1)
		if err != nil {
			// Bare slash at EOF is not trivia; let parser surface the error.
			return b, nil
		}
		switch next[0] {
		case '/':
			if !allowLineComments {
				return b, nil
			}
			_, _ = r.ReadByte()
			for {
				c, e := r.ReadByte()
				if e != nil {
					if errors.Is(e, io.EOF) {
						return 0, io.EOF
					}
					return 0, e
				}
				if c == '\n' || c == '\r' {
					break
				}
			}
		case '*':
			if !allowBlockComments {
				return b, nil
			}
			_, _ = r.ReadByte()
			prevStar := false
			for {
				c, e := r.ReadByte()
				if e != nil {
					if errors.Is(e, io.EOF) {
						return 0, io.EOF
					}
					return 0, e
				}
				if prevStar && c == '/' {
					break
				}
				prevStar = c == '*'
			}
		default:
			return b, nil
		}
	}
}

func scanCompositeValue(r *bufio.Reader, out []byte, closer byte) ([]byte, error) {
	stack := []byte{closer}
	var (
		quote        byte
		escaped      bool
		lineComment  bool
		blockComment bool
		prevStar     bool
	)

	for len(stack) > 0 {
		b, err := r.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		out = append(out, b)

		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if b == '\\' {
				escaped = true
				continue
			}
			if b == quote {
				quote = 0
			}
			continue
		}

		if lineComment {
			if b == '\n' || b == '\r' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if prevStar && b == '/' {
				blockComment = false
				prevStar = false
				continue
			}
			prevStar = b == '*'
			continue
		}

		switch b {
		case '"', '\'':
			quote = b
		case '/':
			next, err := r.Peek(1)
			if err != nil {
				continue
			}
			if next[0] == '/' {
				n, _ := r.ReadByte()
				out = append(out, n)
				lineComment = true
				continue
			}
			if next[0] == '*' {
				n, _ := r.ReadByte()
				out = append(out, n)
				blockComment = true
				prevStar = false
				continue
			}
		case '{':
			stack = append(stack, '}')
		case '[':
			stack = append(stack, ']')
		case '}', ']':
			if len(stack) > 0 && b == stack[len(stack)-1] {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return out, nil
}

func scanQuotedScalar(r *bufio.Reader, out []byte, quote byte) ([]byte, error) {
	escaped := false
	for {
		b, err := r.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		out = append(out, b)

		if escaped {
			escaped = false
			continue
		}
		if b == '\\' {
			escaped = true
			continue
		}
		if b == quote {
			return out, nil
		}
	}
}

func scanLiteralValue(r *bufio.Reader, out []byte, tail string) ([]byte, error) {
	for i := 0; i < len(tail); i++ {
		b, err := r.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

func scanNumberValue(r *bufio.Reader, out []byte) ([]byte, error) {
	for {
		b, err := r.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		if isNumberContinue(b) {
			out = append(out, b)
			continue
		}
		if unreadErr := r.UnreadByte(); unreadErr != nil {
			return nil, unreadErr
		}
		return out, nil
	}
}

func isNumberStart(b byte) bool {
	return b == '-' || (b >= '0' && b <= '9')
}

func isNumberContinue(b byte) bool {
	switch b {
	case '+', '-', '.', 'e', 'E':
		return true
	}
	return b >= '0' && b <= '9'
}

func isJSONSpace(b byte) bool {
	switch b {
	case ' ', '\n', '\r', '\t':
		return true
	default:
		return false
	}
}
