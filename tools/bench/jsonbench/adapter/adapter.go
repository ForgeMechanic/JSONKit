package adapter

import (
	"errors"
	"strings"
)

var (
	// ErrRejected means the input is syntactically invalid for the adapter.
	ErrRejected = errors.New("adapter rejected input")
	// ErrNotSupported means the adapter does not implement this benchmark operation.
	ErrNotSupported = errors.New("adapter operation is not supported")
)

type Profile string

const (
	ProfileStrict   Profile = "strict"
	ProfileExtended Profile = "extended"
)

type Adapter interface {
	Name() string
	Validate(profile Profile, input []byte) error
	DecodeAny(profile Profile, input []byte) (any, error)
	DecodeStruct(profile Profile, input []byte, out any) error
	EncodeStruct(profile Profile, in any) ([]byte, error)
}

func Default() []Adapter {
	return []Adapter{
		NewJSONKit(),
		NewJSONKitNative(),
		NewJSONKitValidateOnly(),
		NewJSONKitTokens(),
		NewJSONKitStructural(),
		NewStdJSON(),
		NewGoJSON(),
		NewJSONIter(),
		NewSegmentIO(),
		NewSonic(),
	}
}

func Select(all []Adapter, filter string) []Adapter {
	filter = strings.TrimSpace(strings.ToLower(filter))
	if filter == "" || filter == "*" || filter == "all" {
		return all
	}

	want := map[string]struct{}{}
	for _, part := range strings.Split(filter, ",") {
		name := strings.TrimSpace(strings.ToLower(part))
		if name == "" {
			continue
		}
		want[name] = struct{}{}
	}
	if len(want) == 0 {
		return all
	}

	out := make([]Adapter, 0, len(all))
	for _, a := range all {
		if _, ok := want[strings.ToLower(a.Name())]; ok {
			out = append(out, a)
		}
	}
	return out
}
