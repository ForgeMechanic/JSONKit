package adapter

import (
	"fmt"
	"io"

	jsonkit "github.com/forgemechanic/jsonkit"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
)

type jsonkitModeAdapter struct {
	name         string
	mode         parse.RetentionMode
	strictNative bool
}

func NewJSONKit() Adapter {
	return jsonkitModeAdapter{name: "jsonkit", mode: parse.RetentionFullCST}
}

func NewJSONKitNative() Adapter {
	return jsonkitModeAdapter{
		name:         "jsonkit-native",
		mode:         parse.RetentionFullCST,
		strictNative: true,
	}
}

func NewJSONKitValidateOnly() Adapter {
	return jsonkitModeAdapter{name: "jsonkit-validate", mode: parse.RetentionValidateOnly}
}

func NewJSONKitTokens() Adapter {
	return jsonkitModeAdapter{name: "jsonkit-tokens", mode: parse.RetentionTokens}
}

func NewJSONKitStructural() Adapter {
	return jsonkitModeAdapter{name: "jsonkit-structural", mode: parse.RetentionStructural}
}

func (a jsonkitModeAdapter) Name() string {
	return a.name
}

func (a jsonkitModeAdapter) Validate(p Profile, input []byte) error {
	src, parsed, err := parseJSONKit(p, input, a.mode)
	_ = src
	if err != nil {
		return err
	}
	if hasError(parsed.Diagnostics) {
		return ErrRejected
	}
	return nil
}

func (a jsonkitModeAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if a.mode != parse.RetentionFullCST {
		return nil, ErrNotSupported
	}

	var out any
	err := decodeWithRoot(p, input, &out, a.strictNative)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (a jsonkitModeAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if a.mode != parse.RetentionFullCST {
		return ErrNotSupported
	}
	if err := decodeWithRoot(p, input, out, a.strictNative); err != nil {
		return ErrRejected
	}
	return nil
}

func (a jsonkitModeAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if a.mode != parse.RetentionFullCST {
		return nil, ErrNotSupported
	}
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := jsonkit.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func decodeWithRoot(p Profile, input []byte, out any, strictNative bool) error {
	switch p {
	case ProfileStrict:
		if !strictNative {
			return jsonkit.Unmarshal(input, out)
		}
		_, err := jsonkit.UnmarshalWithOptions(input, out,
			jsonkit.WithDecodeProfile(jsonkit.ProfileStrict),
			jsonkit.WithDecodeDiagnostics(false),
			jsonkit.WithDecodeStrictNativeBinder(),
		)
		return err
	case ProfileExtended:
		_, err := jsonkit.UnmarshalWithOptions(input, out,
			jsonkit.WithDecodeProfile(jsonkit.ProfileJSON5),
			jsonkit.WithDecodeDiagnostics(false),
		)
		return err
	default:
		return fmt.Errorf("unsupported profile %q", p)
	}
}

func parseJSONKit(p Profile, input []byte, mode parse.RetentionMode) (benchSource, parse.Result, error) {
	profileID, err := profileFor(p)
	if err != nil {
		return benchSource{}, parse.Result{}, err
	}
	profileDef, ok := profile.Lookup(profileID)
	if !ok {
		return benchSource{}, parse.Result{}, fmt.Errorf("jsonkit profile is unavailable: %q", profileID)
	}
	src := benchSource{name: "bench.json", data: input}
	return src, parse.ParseWithOptions(src, parse.Options{
		Profile:       profileDef,
		RetentionMode: mode,
	}), nil
}

func profileFor(p Profile) (profile.ProfileID, error) {
	switch p {
	case ProfileStrict:
		return profile.ProfileStrict, nil
	case ProfileExtended:
		return profile.ProfileJSON5, nil
	default:
		return "", fmt.Errorf("unsupported profile %q", p)
	}
}

func hasError(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			return true
		}
	}
	return false
}

type benchSource struct {
	name string
	data []byte
}

func (s benchSource) Name() string {
	return s.name
}

func (s benchSource) Len() int64 {
	return int64(len(s.data))
}

func (s benchSource) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off > int64(len(s.data)) {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off == int64(len(s.data)) {
		return 0, io.EOF
	}
	n := copy(p, s.data[int(off):])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (s benchSource) Bytes() []byte {
	return s.data
}
