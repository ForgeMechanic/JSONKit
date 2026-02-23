package adapter

import jsoniter "github.com/json-iterator/go"

type jsonIterAdapter struct{}

func NewJSONIter() Adapter {
	return jsonIterAdapter{}
}

func (jsonIterAdapter) Name() string {
	return "jsoniter"
}

func (jsonIterAdapter) Validate(p Profile, input []byte) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	// jsoniter.Valid accepts trailing-junk and multiple top-level values.
	// RawMessage unmarshal enforces one-document strict semantics.
	var probe jsoniter.RawMessage
	if err := jsoniter.Unmarshal(input, &probe); err != nil {
		return ErrRejected
	}
	return nil
}

func (jsonIterAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	var out any
	if err := jsoniter.Unmarshal(input, &out); err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (jsonIterAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if err := jsoniter.Unmarshal(input, out); err != nil {
		return ErrRejected
	}
	return nil
}

func (jsonIterAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := jsoniter.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}
