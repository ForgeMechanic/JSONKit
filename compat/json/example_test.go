package json_test

import (
	"bytes"
	"fmt"
	"strings"

	jsoncompat "github.com/forgemechanic/jsonkit/compat/json"
)

func ExampleUnmarshal() {
	var dst struct {
		Name string `json:"name"`
	}
	err := jsoncompat.Unmarshal([]byte(`{"name":"jsonkit"}`), &dst)

	fmt.Println(dst.Name)
	fmt.Println(err == nil)
	// Output:
	// jsonkit
	// true
}

func ExampleDecoder() {
	dec := jsoncompat.NewDecoder(strings.NewReader(`{"id":7}`))
	var dst map[string]any
	err := dec.Decode(&dst)

	fmt.Println(err == nil)
	fmt.Println(dst["id"])
	// Output:
	// true
	// 7
}

func ExampleMarshal() {
	out, err := jsoncompat.Marshal(struct {
		ID int `json:"id"`
	}{ID: 9})

	fmt.Println(err == nil)
	fmt.Println(string(out))
	// Output:
	// true
	// {"id":9}
}

func ExampleEncoder() {
	var buf bytes.Buffer
	enc := jsoncompat.NewEncoder(&buf)
	err := enc.Encode(map[string]int{"id": 5})

	fmt.Println(err == nil)
	fmt.Printf("%q\n", buf.String())
	// Output:
	// true
	// "{\"id\":5}\n"
}
