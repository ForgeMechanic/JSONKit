package adapter

import segmentjson "github.com/segmentio/encoding/json"

type segmentIOAdapter struct{}

func NewSegmentIO() Adapter {
	return segmentIOAdapter{}
}

func (segmentIOAdapter) Name() string {
	return "segmentio"
}

func (segmentIOAdapter) Validate(p Profile, input []byte) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if segmentjson.Valid(input) {
		return nil
	}
	return ErrRejected
}

func (segmentIOAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	var out any
	if err := segmentjson.Unmarshal(input, &out); err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (segmentIOAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if err := segmentjson.Unmarshal(input, out); err != nil {
		return ErrRejected
	}
	return nil
}

func (segmentIOAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := segmentjson.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}
