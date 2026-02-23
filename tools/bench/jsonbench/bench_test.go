package jsonbench

import (
	"errors"
	"fmt"
	"testing"

	"github.com/forgemechanic/jsonkit/tools/bench/jsonbench/adapter"
	"github.com/forgemechanic/jsonkit/tools/bench/jsonbench/config"
	"github.com/forgemechanic/jsonkit/tools/bench/jsonbench/corpus"
)

var (
	sinkAny    any
	sinkStruct any
	sinkBytes  []byte
)

func BenchmarkValidateValid(b *testing.B) {
	bench := newBenchMatrix(b)
	for _, a := range bench.adapters {
		for _, p := range bench.settings.Profiles {
			for _, c := range bench.validCases {
				if !bench.settings.IncludeSize(c.Name) {
					continue
				}
				a := a
				p := p
				c := c
				b.Run(fmt.Sprintf("%s/%s/%s/%s", a.Name(), p, c.Suite, c.Name), func(b *testing.B) {
					if testing.Short() && c.Name == "large" {
						b.Skip("skip large in short mode")
					}
					probeErr := a.Validate(p, c.Data)
					if errors.Is(probeErr, adapter.ErrNotSupported) {
						b.Skip("adapter does not support Validate for this profile")
					}
					if probeErr != nil {
						b.Fatalf("validate probe failed: %v", probeErr)
					}

					b.ReportAllocs()
					b.SetBytes(int64(len(c.Data)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if err := a.Validate(p, c.Data); err != nil {
							b.Fatalf("validate valid input: %v", err)
						}
					}
				})
			}
		}
	}
}

func BenchmarkValidateInvalid(b *testing.B) {
	bench := newBenchMatrix(b)
	for _, a := range bench.adapters {
		for _, p := range bench.settings.Profiles {
			for _, c := range bench.invalidCases {
				if !bench.settings.IncludeSize(c.Name) {
					continue
				}
				a := a
				p := p
				c := c
				b.Run(fmt.Sprintf("%s/%s/%s/%s", a.Name(), p, c.Suite, c.Name), func(b *testing.B) {
					if testing.Short() && c.Name == "large" {
						b.Skip("skip large in short mode")
					}
					probeErr := a.Validate(p, c.Data)
					if errors.Is(probeErr, adapter.ErrNotSupported) {
						b.Skip("adapter does not support Validate for this profile")
					}
					if !errors.Is(probeErr, adapter.ErrRejected) {
						if probeErr == nil {
							b.Fatal("expected ErrRejected for invalid input probe, got nil")
						}
						b.Fatalf("expected ErrRejected from probe, got: %v", probeErr)
					}

					b.ReportAllocs()
					b.SetBytes(int64(len(c.Data)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						err := a.Validate(p, c.Data)
						if !errors.Is(err, adapter.ErrRejected) {
							if err == nil {
								b.Fatal("expected ErrRejected for invalid input, got nil")
							}
							b.Fatalf("expected ErrRejected, got: %v", err)
						}
					}
				})
			}
		}
	}
}

func BenchmarkDecodeAny(b *testing.B) {
	bench := newBenchMatrix(b)
	for _, a := range bench.adapters {
		for _, p := range bench.settings.Profiles {
			for _, c := range bench.validCases {
				if !bench.settings.IncludeSize(c.Name) {
					continue
				}
				a := a
				p := p
				c := c
				b.Run(fmt.Sprintf("%s/%s/%s/%s", a.Name(), p, c.Suite, c.Name), func(b *testing.B) {
					if testing.Short() && c.Name == "large" {
						b.Skip("skip large in short mode")
					}
					probe, err := a.DecodeAny(p, c.Data)
					if errors.Is(err, adapter.ErrNotSupported) {
						b.Skip("adapter does not support DecodeAny")
					}
					if err != nil {
						b.Fatalf("decode probe failed: %v", err)
					}
					sinkAny = probe

					b.ReportAllocs()
					b.SetBytes(int64(len(c.Data)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						v, err := a.DecodeAny(p, c.Data)
						if err != nil {
							b.Fatalf("decode any failed: %v", err)
						}
						sinkAny = v
					}
				})
			}
		}
	}
}

func BenchmarkDecodeStruct(b *testing.B) {
	bench := newBenchMatrix(b)
	for _, a := range bench.adapters {
		for _, p := range bench.settings.Profiles {
			for _, c := range bench.structCases {
				if !bench.settings.IncludeSize(c.Name) {
					continue
				}
				a := a
				p := p
				c := c
				b.Run(fmt.Sprintf("%s/%s/%s/%s", a.Name(), p, c.Suite, c.Name), func(b *testing.B) {
					if testing.Short() && c.Name == "large" {
						b.Skip("skip large in short mode")
					}
					probe := c.NewTarget()
					err := a.DecodeStruct(p, c.Data, probe)
					if errors.Is(err, adapter.ErrNotSupported) {
						b.Skip("adapter does not support DecodeStruct")
					}
					if err != nil {
						b.Fatalf("decode struct probe failed: %v", err)
					}
					sinkStruct = probe

					b.ReportAllocs()
					b.SetBytes(int64(len(c.Data)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						target := c.NewTarget()
						if err := a.DecodeStruct(p, c.Data, target); err != nil {
							b.Fatalf("decode struct failed: %v", err)
						}
						sinkStruct = target
					}
				})
			}
		}
	}
}

func BenchmarkEncodeStruct(b *testing.B) {
	bench := newBenchMatrix(b)
	for _, a := range bench.adapters {
		for _, p := range bench.settings.Profiles {
			for _, c := range bench.structCases {
				if !bench.settings.IncludeSize(c.Name) {
					continue
				}
				a := a
				p := p
				c := c
				b.Run(fmt.Sprintf("%s/%s/%s/%s", a.Name(), p, c.Suite, c.Name), func(b *testing.B) {
					if testing.Short() && c.Name == "large" {
						b.Skip("skip large in short mode")
					}
					target := c.NewTarget()
					if err := a.DecodeStruct(p, c.Data, target); errors.Is(err, adapter.ErrNotSupported) {
						b.Skip("adapter does not support DecodeStruct")
					} else if err != nil {
						b.Fatalf("decode setup failed: %v", err)
					}

					probe, err := a.EncodeStruct(p, target)
					if errors.Is(err, adapter.ErrNotSupported) {
						b.Skip("adapter does not support EncodeStruct")
					}
					if err != nil {
						b.Fatalf("encode probe failed: %v", err)
					}
					sinkBytes = probe

					b.ReportAllocs()
					b.SetBytes(int64(len(probe)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						out, err := a.EncodeStruct(p, target)
						if err != nil {
							b.Fatalf("encode struct failed: %v", err)
						}
						sinkBytes = out
					}
				})
			}
		}
	}
}

type benchMatrix struct {
	settings     config.Settings
	adapters     []adapter.Adapter
	validCases   []corpus.DocumentCase
	invalidCases []corpus.DocumentCase
	structCases  []corpus.StructCase
}

func newBenchMatrix(b *testing.B) benchMatrix {
	b.Helper()
	settings := config.Load()
	selected := adapter.Select(adapter.Default(), settings.AdapterFilter)
	if len(selected) == 0 {
		b.Fatalf("no adapters selected: JSON_BENCH_ADAPTERS=%q", settings.AdapterFilter)
	}
	return benchMatrix{
		settings:     settings,
		adapters:     selected,
		validCases:   corpus.ValidCases(settings.CorpusFilter),
		invalidCases: corpus.InvalidCases(settings.CorpusFilter),
		structCases:  corpus.StructCases(settings.CorpusFilter),
	}
}
