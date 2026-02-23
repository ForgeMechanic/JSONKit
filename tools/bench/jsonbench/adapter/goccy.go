package adapter

import gojson "github.com/goccy/go-json"

type goJSONAdapter struct{}

func NewGoJSON() Adapter {
	return goJSONAdapter{}
}

func (goJSONAdapter) Name() string {
	return "goccy"
}

func (goJSONAdapter) Validate(p Profile, input []byte) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if gojson.Valid(input) {
		return nil
	}
	return ErrRejected
}

func (goJSONAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	var out any
	if err := gojson.Unmarshal(input, &out); err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (goJSONAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if err := gojson.Unmarshal(input, out); err != nil {
		return ErrRejected
	}
	return nil
}

func (goJSONAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := gojson.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}
