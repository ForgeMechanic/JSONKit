package adapter

import "github.com/bytedance/sonic"

type sonicAdapter struct{}

func NewSonic() Adapter {
	return sonicAdapter{}
}

func (sonicAdapter) Name() string {
	return "sonic"
}

func (sonicAdapter) Validate(p Profile, input []byte) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if sonic.Valid(input) {
		return nil
	}
	return ErrRejected
}

func (sonicAdapter) DecodeAny(p Profile, input []byte) (any, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	var out any
	if err := sonic.Unmarshal(input, &out); err != nil {
		return nil, ErrRejected
	}
	return out, nil
}

func (sonicAdapter) DecodeStruct(p Profile, input []byte, out any) error {
	if p != ProfileStrict {
		return ErrNotSupported
	}
	if err := sonic.Unmarshal(input, out); err != nil {
		return ErrRejected
	}
	return nil
}

func (sonicAdapter) EncodeStruct(p Profile, in any) ([]byte, error) {
	if p != ProfileStrict {
		return nil, ErrNotSupported
	}
	out, err := sonic.Marshal(in)
	if err != nil {
		return nil, ErrRejected
	}
	return out, nil
}
