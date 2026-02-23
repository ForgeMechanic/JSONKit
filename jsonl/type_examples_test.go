package jsonl_test

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/sem"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
	"github.com/forgemechanic/jsonkit/jsonl"
)

func ExampleOptions() {
	p, _ := profile.Lookup(profile.ProfileJSON5)
	opts := jsonl.Options{
		Profile:        p,
		SkipBlankLines: true,
	}

	fmt.Println(opts.Profile.ID)
	fmt.Println(opts.SkipBlankLines)
	// Output:
	// json5
	// true
}

func ExampleRecordRef() {
	ref := jsonl.RecordRef{
		Index: 3,
		Line:  10,
		Span:  span.New(100, 120),
	}

	fmt.Println(ref.Index, ref.Line, ref.Span.Start, ref.Span.End)
	// Output:
	// 3 10 100 120
}

func ExampleRecord() {
	src := source.NewBytes("records.jsonl", []byte("{\"id\":1}\n"))
	doc, _ := jsonl.Open(src, jsonl.DefaultOptions())
	rec, _ := doc.Record(0)

	fmt.Println(rec.Ref.Index)
	fmt.Println(len(rec.Raw) > 0)
	fmt.Println(rec.Value.Kind == sem.KindObject)
	// Output:
	// 0
	// true
	// true
}

func ExampleDocument() {
	src := source.NewBytes("records.jsonl", []byte("{\"id\":1}\n{\"id\":2}\n"))
	doc, _ := jsonl.Open(src, jsonl.DefaultOptions())

	fmt.Println(doc.Count())
	fmt.Println(doc.Records()[0].Line)
	// Output:
	// 2
	// 1
}
