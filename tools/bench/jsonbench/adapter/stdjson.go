package adapter

import (
	stdjson "encoding/json"
)

type stdJSONAdapter struct{}

func NewStdJSON() Adapter {
	return stdJSONAdapter{}
}

func (stdJSONAdapter) Name() string {
	return "stdjson"
}

func (stdJSONAdapter) Validate(p Profile, input []byte) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if stdjson.Valid(input) {
		return nil
	}
	return ErrRejected
}

func (stdJSONAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	var out any
	if err := stdjson.Unmarshal(input, &out); err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (stdJSONAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if err := stdjson.Unmarshal(input, out); err != nil {
		return ErrRejected
	}
	return nil
}

func (stdJSONAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := stdjson.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}
