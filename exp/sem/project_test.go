package sem

import (
	"errors"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func mustProject(t *testing.T, input string, pid profile.ProfileID) Result {
	t.Helper()
	src := source.NewBytes("x.json", []byte(input))
	pr := parse.Parse(src, mustProfile(t, pid))
	return Project(src, pr.Tree)
}

func keyPath(k string) Path {
	return Path{}.AppendKey(k)
}

func indexPath(i int) Path {
	return Path{}.AppendIndex(i)
}

func TestKindString(t *testing.T) {
	cases := []struct {
		kind Kind
		want string
	}{
		{KindObject, "Object"},
		{KindArray, "Array"},
		{KindString, "String"},
		{KindNumber, "Number"},
		{KindBool, "Bool"},
		{KindNull, "Null"},
		{KindInvalid, "Invalid"},
		{Kind(255), "Kind(255)"},
	}
	for _, tc := range cases {
		if got := tc.kind.String(); got != tc.want {
			t.Fatalf("unexpected kind string for %d: got=%q want=%q", tc.kind, got, tc.want)
		}
	}
}

func TestProjectBasicObject(t *testing.T) {
	res := mustProject(t, `{ "a": 1, "b": true, "c": null }`, profile.ProfileStrict)
	root := res.Root
	if root.Kind != KindObject {
		t.Fatalf("expected object root, got %v", root.Kind)
	}
	if len(root.Object) != 3 {
		t.Fatalf("expected 3 members, got %d", len(root.Object))
	}

	if root.Object[0].Key != "a" || root.Object[0].Value.Kind != KindNumber {
		t.Fatalf("unexpected first member projection")
	}
	if root.Object[1].Key != "b" || root.Object[1].Value.Kind != KindBool || !root.Object[1].Value.Bool {
		t.Fatalf("unexpected second member projection")
	}
	if root.Object[2].Key != "c" || root.Object[2].Value.Kind != KindNull {
		t.Fatalf("unexpected third member projection")
	}

	for i := range root.Object {
		if root.Object[i].Span.IsZero() {
			t.Fatalf("member span should not be zero at index %d", i)
		}
		if root.Object[i].Value.Span.IsZero() {
			t.Fatalf("value span should not be zero at index %d", i)
		}
	}

	if got := root.Object[0].Value.Path.String(); got != "/a" {
		t.Fatalf("unexpected path for a: %q", got)
	}
	if got := root.Object[1].Value.Path.String(); got != "/b" {
		t.Fatalf("unexpected path for b: %q", got)
	}
	if got := root.Object[2].Value.Path.String(); got != "/c" {
		t.Fatalf("unexpected path for c: %q", got)
	}
	if got := countDiagCode(res.Diagnostics, diagMissingChild); got != 0 {
		t.Fatalf("unexpected %s diagnostics for valid object: got %d", diagMissingChild, got)
	}
}

func TestProjectArrayPaths(t *testing.T) {
	res := mustProject(t, `[1, 2, 3]`, profile.ProfileStrict)
	if res.Root.Kind != KindArray {
		t.Fatalf("expected array root")
	}
	if len(res.Root.Array) != 3 {
		t.Fatalf("expected 3 items")
	}
	for i := range res.Root.Array {
		if res.Root.Array[i].Kind != KindNumber {
			t.Fatalf("expected number at index %d", i)
		}
		wantPath := "/" + string(rune('0'+i))
		if got := res.Root.Array[i].Path.String(); got != wantPath {
			t.Fatalf("unexpected path at %d: got=%q want=%q", i, got, wantPath)
		}
	}
}

func TestProjectNestedPaths(t *testing.T) {
	res := mustProject(t, `{"items":[{"x":1},2]}`, profile.ProfileStrict)
	if res.Root.Kind != KindObject || len(res.Root.Object) != 1 {
		t.Fatalf("unexpected root projection")
	}
	items := res.Root.Object[0].Value
	if items.Kind != KindArray || len(items.Array) != 2 {
		t.Fatalf("unexpected items array projection")
	}
	first := items.Array[0]
	if first.Kind != KindObject || len(first.Object) != 1 {
		t.Fatalf("unexpected first nested object")
	}
	if got := first.Object[0].Value.Path.String(); got != "/items/0/x" {
		t.Fatalf("unexpected nested path: %q", got)
	}
	if got := items.Array[1].Path.String(); got != "/items/1" {
		t.Fatalf("unexpected nested array path: %q", got)
	}
}

func TestProjectDuplicateKeysPreserved(t *testing.T) {
	res := mustProject(t, `{ "a": 1, "a": 2 }`, profile.ProfileStrict)
	if res.Root.Kind != KindObject {
		t.Fatalf("expected object root")
	}
	if len(res.Root.Object) != 2 {
		t.Fatalf("expected both duplicate members preserved")
	}
	if res.Root.Object[0].Key != "a" || res.Root.Object[1].Key != "a" {
		t.Fatalf("expected duplicate key names")
	}
	if res.Root.Object[0].Value.Number != "1" {
		t.Fatalf("unexpected first duplicate value: %q", res.Root.Object[0].Value.Number)
	}
	if res.Root.Object[1].Value.Number != "2" {
		t.Fatalf("unexpected second duplicate value: %q", res.Root.Object[1].Value.Number)
	}
}

func TestProjectInvalidRecoveryProjection(t *testing.T) {
	res := mustProject(t, `{ "a": }`, profile.ProfileStrict)
	if res.Root.Kind != KindObject || len(res.Root.Object) != 1 {
		t.Fatalf("expected object with one member")
	}
	if res.Root.Object[0].Value.Kind != KindInvalid {
		t.Fatalf("expected invalid value from recovered parse")
	}
	if res.Root.Object[0].Value.Path.String() != "/a" {
		t.Fatalf("expected invalid value path to be assigned")
	}
	if res.Root.Object[0].Value.Span.Start < 0 || res.Root.Object[0].Value.Span.End < 0 {
		t.Fatalf("expected non-negative span")
	}
}

func TestProjectMissingMemberValueDiagnosticForMalformedCST(t *testing.T) {
	src := source.NewBytes("x.json", []byte(`{"a"}`))
	tree := cst.NewTree(nil)

	key := tree.NewNode(cst.KindString, span.New(1, 4), 0, 0)
	member := tree.NewNode(cst.KindMember, span.New(1, 4), 0, 0, key)
	obj := tree.NewNode(cst.KindObject, span.New(0, 5), 0, 0, member)
	doc := tree.NewNode(cst.KindDocument, span.New(0, 5), 0, 0, obj)
	tree.SetRoot(doc)

	res := Project(src, tree)
	if got := countDiagCode(res.Diagnostics, diagMissingChild); got != 1 {
		t.Fatalf("expected exactly one %s diagnostic, got %d", diagMissingChild, got)
	}
	if res.Root.Kind != KindObject || len(res.Root.Object) != 1 {
		t.Fatalf("unexpected root projection: %#v", res.Root)
	}
	if res.Root.Object[0].Value.Kind != KindInvalid {
		t.Fatalf("expected invalid member value for missing child")
	}
}

func TestProjectDeterminism(t *testing.T) {
	src := source.NewBytes("d.json", []byte(`{ "a": 1, "a": [2,3], "b": }`))
	p := mustProfile(t, profile.ProfileStrict)
	tree := parse.Parse(src, p).Tree

	r1 := Project(src, tree)
	r2 := Project(src, tree)

	if !reflect.DeepEqual(r1.Root, r2.Root) {
		t.Fatalf("semantic projection root is not deterministic")
	}
	if !reflect.DeepEqual(diagSig(r1), diagSig(r2)) {
		t.Fatalf("semantic projection diagnostics are not deterministic")
	}
}

func TestLookup(t *testing.T) {
	res := mustProject(t, `{"a":{"b":[1,2]}}`, profile.ProfileStrict)
	got, ok := res.Root.Lookup(Path{}.AppendKey("a").AppendKey("b").AppendIndex(1))
	if !ok {
		t.Fatalf("expected lookup success")
	}
	if got.Kind != KindNumber || got.Number != "2" {
		t.Fatalf("unexpected lookup value")
	}
	if _, ok := res.Root.Lookup(keyPath("missing")); ok {
		t.Fatalf("expected lookup miss")
	}
	if _, ok := res.Root.Lookup(indexPath(0)); ok {
		t.Fatalf("expected lookup failure for wrong segment type")
	}
}

func TestProjectWithOptionsDisablePathsAndDiagnostics(t *testing.T) {
	src := source.NewBytes("opts.json", []byte(`{"a": }`))
	p := mustProfile(t, profile.ProfileStrict)
	tree := parse.Parse(src, p).Tree

	res := ProjectWithOptions(src, tree, ProjectOptions{
		IncludePaths:       false,
		IncludeDiagnostics: false,
	})

	if len(res.Diagnostics) != 0 {
		t.Fatalf("expected diagnostics disabled, got %d", len(res.Diagnostics))
	}
	if res.Root.Kind != KindObject || len(res.Root.Object) != 1 {
		t.Fatalf("unexpected projected root: %#v", res.Root)
	}
	if res.Root.Path != nil {
		t.Fatalf("expected root path to be omitted")
	}
	if res.Root.Object[0].Value.Path != nil {
		t.Fatalf("expected value path to be omitted")
	}
}

func TestProjectInvalidRootAndNodeReferences(t *testing.T) {
	src := source.NewBytes("bad.json", []byte("{}"))

	empty := cst.NewTree(nil)
	res := Project(src, empty)
	if res.Root.Kind != KindInvalid {
		t.Fatalf("missing root should produce invalid root value")
	}
	if countDiagCode(res.Diagnostics, diagInvalidRoot) != 1 {
		t.Fatalf("expected %s diagnostic", diagInvalidRoot)
	}

	tree := cst.NewTree(nil)
	tree.SetRoot(cst.NodeID(42))
	res = Project(src, tree)
	if countDiagCode(res.Diagnostics, diagInvalidNodeRef) != 1 {
		t.Fatalf("expected %s diagnostic", diagInvalidNodeRef)
	}
}

type semFailingSource struct {
	data []byte
}

func (s semFailingSource) Name() string { return "failing" }
func (s semFailingSource) Len() int64   { return int64(len(s.data)) }
func (s semFailingSource) ReadAt(_ []byte, _ int64) (int, error) {
	return 0, errors.New("read failed")
}

func TestProjectSourceReadDiagnosticFromTokenExtraction(t *testing.T) {
	tree := cst.NewTreeOwned([]lex.Token{
		{Kind: lex.KindString, Span: span.New(0, 3)},
		{Kind: lex.KindEOF, Span: span.New(3, 3)},
	})
	str := tree.NewNode(cst.KindString, span.New(0, 3), 0, 1)
	val := tree.NewNode(cst.KindValue, span.New(0, 3), 0, 1, str)
	tree.SetRoot(val)

	res := Project(semFailingSource{data: []byte(`"x"`)}, tree)
	if res.Root.Kind != KindString {
		t.Fatalf("expected string root, got %v", res.Root.Kind)
	}
	if countDiagCode(res.Diagnostics, diagSourceRead) != 1 {
		t.Fatalf("expected one %s diagnostic, got %d", diagSourceRead, countDiagCode(res.Diagnostics, diagSourceRead))
	}
}

type dSig struct {
	Code  string
	Start int64
	End   int64
}

func diagSig(r Result) []dSig {
	out := make([]dSig, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		out = append(out, dSig{
			Code:  d.Code,
			Start: d.Span.Start,
			End:   d.Span.End,
		})
	}
	return out
}

func countDiagCode(diags []diag.Diagnostic, code string) int {
	count := 0
	for _, d := range diags {
		if d.Code == code {
			count++
		}
	}
	return count
}
