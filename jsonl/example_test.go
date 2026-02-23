package jsonl_test

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/jsonl"
)

func ExampleOpen() {
	src := source.NewBytes("records.jsonl", []byte("{\"id\":1}\n{\"id\":2}\n"))
	p, _ := profile.Lookup(profile.ProfileStrict)

	doc, err := jsonl.Open(src, jsonl.Options{Profile: p})
	fmt.Println(err == nil)
	fmt.Println(doc.Count())

	rec, _ := doc.Record(1)
	raw, _ := doc.Raw(1)
	fmt.Println(rec.Ref.Index, rec.Ref.Line)
	fmt.Println(string(raw))
	// Output:
	// true
	// 2
	// 1 2
	// {"id":2}
}

func ExampleDefaultOptions() {
	src := source.NewBytes("records.jsonl", []byte("\n{\"id\":1}\n\n{\"id\":2}\n"))
	doc, err := jsonl.Open(src, jsonl.DefaultOptions())

	fmt.Println(err == nil)
	fmt.Println(doc.Count())
	// Output:
	// true
	// 2
}

func ExampleDocument_Next() {
	src := source.NewBytes("records.jsonl", []byte("{\"id\":1}\n{\"id\":2}\n{\"id\":3}\n"))
	doc, _ := jsonl.Open(src, jsonl.DefaultOptions())

	next, _ := doc.Next(0)
	prev, _ := doc.Prev(2)
	fmt.Println(next.Ref.Index)
	fmt.Println(prev.Ref.Index)
	// Output:
	// 1
	// 1
}
