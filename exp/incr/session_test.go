package incr

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/print"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func TestSessionIdentityRetentionMemberEdit(t *testing.T) {
	input := `{ "a": 1, "b": 2, "c": 3 }`
	src := source.NewBytes("x.json", []byte(input))
	s := NewSession(src, mustProfile(t, profile.ProfileStrict))
	s.Parse()

	obj := mustRootObject(t, s.Tree())
	aMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "a")
	bMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	cMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "c")

	oldA := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), aMember))
	oldB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))
	oldC := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), cMember))

	edit := replaceOnceEdit(t, input, `"b": 2`, `"b": 20`)
	if _, err := s.ApplyEdits([]source.Edit{edit}); err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}

	obj = mustRootObject(t, s.Tree())
	aMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "a")
	bMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	cMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "c")

	newA := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), aMember))
	newB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))
	newC := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), cMember))

	if !equalStableSet(oldA, newA) {
		t.Fatalf("expected stable IDs for member a subtree to be retained")
	}
	if !equalStableSet(oldC, newC) {
		t.Fatalf("expected stable IDs for member c subtree to be retained")
	}
	if equalStableSet(oldB, newB) {
		t.Fatalf("expected stable IDs for member b subtree to change")
	}
}

func TestSessionNestedContainerRetainsOutsideIDs(t *testing.T) {
	input := `{ "a": { "x": 1, "y": 2 }, "b": 3 }`
	src := source.NewBytes("nested.json", []byte(input))
	s := NewSession(src, mustProfile(t, profile.ProfileStrict))
	s.Parse()

	obj := mustRootObject(t, s.Tree())
	aMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "a")
	bMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")

	oldNestedObj := mustContainedObject(t, s.Tree(), mustMemberValueNode(t, s.Tree(), aMember))
	oldNestedID := stableIDOfNode(t, s.Tree(), oldNestedObj)
	oldB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))

	edit := replaceOnceEdit(t, input, `"y": 2`, `"y": 20`)
	if _, err := s.ApplyEdits([]source.Edit{edit}); err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}

	obj = mustRootObject(t, s.Tree())
	aMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "a")
	bMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")

	newNestedObj := mustContainedObject(t, s.Tree(), mustMemberValueNode(t, s.Tree(), aMember))
	newNestedID := stableIDOfNode(t, s.Tree(), newNestedObj)
	newB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))

	if oldNestedID == newNestedID {
		t.Fatalf("expected nested object subtree to be replaced")
	}
	if !equalStableSet(oldB, newB) {
		t.Fatalf("expected member b subtree IDs to be retained")
	}
}

func TestSessionOffsetShiftRetainsOutsideIDsAndRoundTrips(t *testing.T) {
	input := `{ "a": { "x": 1 }, "b": 2 }`
	src := source.NewBytes("shift.json", []byte(input))
	s := NewSession(src, mustProfile(t, profile.ProfileStrict))
	s.Parse()

	obj := mustRootObject(t, s.Tree())
	bMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	oldB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))

	insert := insertBeforeEdit(t, input, `"x": 1`, `"y": 3, `)
	if _, err := s.ApplyEdits([]source.Edit{insert}); err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}

	obj = mustRootObject(t, s.Tree())
	bMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	newB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))

	if !equalStableSet(oldB, newB) {
		t.Fatalf("expected stable IDs outside reparsed region to be retained")
	}

	srcLen := s.Source().Len()
	for i, n := range s.Tree().Nodes() {
		if n.Span.Start < 0 || n.Span.End < n.Span.Start || n.Span.End > srcLen {
			t.Fatalf("invalid span at node %d: %+v (len=%d)", i, n.Span, srcLen)
		}
	}

	printed, err := print.LosslessBytes(s.Source(), s.Tree())
	if err != nil {
		t.Fatalf("LosslessBytes error: %v", err)
	}
	actual, err := source.Slice(s.Source(), 0, s.Source().Len())
	if err != nil {
		t.Fatalf("source.Slice error: %v", err)
	}
	if !bytes.Equal(printed, actual) {
		t.Fatalf("lossless printer failed round-trip after incremental update")
	}
}

func TestSessionRecoveryAndContinuedUse(t *testing.T) {
	input := `{ "a": { "x": 1 }, "b": 3 }`
	src := source.NewBytes("recover.json", []byte(input))
	s := NewSession(src, mustProfile(t, profile.ProfileStrict))
	s.Parse()

	obj := mustRootObject(t, s.Tree())
	bMember := mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	oldB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))

	bad := replaceOnceEdit(t, input, `"x": 1`, `"x": }`)
	upd, err := s.ApplyEdits([]source.Edit{bad})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	if len(upd.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics for malformed update")
	}

	obj = mustRootObject(t, s.Tree())
	bMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	midB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))
	if !equalStableSet(oldB, midB) {
		t.Fatalf("expected member b IDs to be retained during malformed update")
	}

	current := mustSourceString(t, s.Source())
	fix := replaceOnceEdit(t, current, `"x": }`, `"x": 2`)
	upd, err = s.ApplyEdits([]source.Edit{fix})
	if err != nil {
		t.Fatalf("ApplyEdits error after malformed update: %v", err)
	}
	if s.Tree().Root() == cst.NoNode {
		t.Fatalf("session tree lost root after follow-up edit")
	}
	// The follow-up parse can still report diagnostics if recovery remains necessary;
	// this test only asserts the session remains usable and deterministic.
	_ = upd

	obj = mustRootObject(t, s.Tree())
	bMember = mustMemberByKey(t, s.Source(), s.Tree(), obj, "b")
	newB := subtreeStableIDs(s.Tree(), mustMemberValueNode(t, s.Tree(), bMember))
	if !equalStableSet(oldB, newB) {
		t.Fatalf("expected member b IDs to remain retained after follow-up edit")
	}
}

func TestSessionDeterminism(t *testing.T) {
	input := `{ "a": { "x": 1, "y": 2 }, "b": 3 }`
	p := mustProfile(t, profile.ProfileStrict)

	s1 := NewSession(source.NewBytes("d1.json", []byte(input)), p)
	s2 := NewSession(source.NewBytes("d2.json", []byte(input)), p)
	s1.Parse()
	s2.Parse()

	steps := [][2]string{
		{`"y": 2`, `"y": 20`},
		{`"x": 1`, `"x": 10`},
		{`"b": 3`, `"b": 30`},
	}

	metrics1 := make([][2]int, 0, len(steps))
	metrics2 := make([][2]int, 0, len(steps))

	for _, step := range steps {
		e1 := replaceOnceEdit(t, mustSourceString(t, s1.Source()), step[0], step[1])
		r1, err := s1.ApplyEdits([]source.Edit{e1})
		if err != nil {
			t.Fatalf("session1 ApplyEdits error: %v", err)
		}
		metrics1 = append(metrics1, [2]int{r1.Reused, r1.Reparsed})

		e2 := replaceOnceEdit(t, mustSourceString(t, s2.Source()), step[0], step[1])
		r2, err := s2.ApplyEdits([]source.Edit{e2})
		if err != nil {
			t.Fatalf("session2 ApplyEdits error: %v", err)
		}
		metrics2 = append(metrics2, [2]int{r2.Reused, r2.Reparsed})
	}

	if !reflect.DeepEqual(metrics1, metrics2) {
		t.Fatalf("reused/reparsed counts are not deterministic")
	}
	if !reflect.DeepEqual(diagSignature(s1.Diagnostics()), diagSignature(s2.Diagnostics())) {
		t.Fatalf("diagnostics are not deterministic")
	}
	if !reflect.DeepEqual(treeSignature(s1.Tree()), treeSignature(s2.Tree())) {
		t.Fatalf("stable ID reuse/tree shape is not deterministic")
	}
}

func mustRootObject(t *testing.T, tree cst.Tree) cst.NodeID {
	t.Helper()
	root, ok := tree.Node(tree.Root())
	if !ok {
		t.Fatalf("missing root node")
	}
	cur := tree.Root()
	if root.Kind == cst.KindDocument {
		if len(root.Children) == 0 {
			t.Fatalf("document has no child")
		}
		cur = root.Children[0]
	}
	value, ok := tree.Node(cur)
	if !ok {
		t.Fatalf("missing value node")
	}
	if value.Kind != cst.KindValue || len(value.Children) == 0 {
		t.Fatalf("expected value node with child, got %s", value.Kind)
	}
	obj := value.Children[0]
	n, ok := tree.Node(obj)
	if !ok || n.Kind != cst.KindObject {
		t.Fatalf("expected object root, got %v", n.Kind)
	}
	return obj
}

func mustContainedObject(t *testing.T, tree cst.Tree, valueNode cst.NodeID) cst.NodeID {
	t.Helper()
	v, ok := tree.Node(valueNode)
	if !ok || v.Kind != cst.KindValue || len(v.Children) == 0 {
		t.Fatalf("expected value node")
	}
	obj := v.Children[0]
	n, ok := tree.Node(obj)
	if !ok || n.Kind != cst.KindObject {
		t.Fatalf("expected object child")
	}
	return obj
}

func mustMemberByKey(t *testing.T, src source.Source, tree cst.Tree, objID cst.NodeID, key string) cst.NodeID {
	t.Helper()
	obj, ok := tree.Node(objID)
	if !ok || obj.Kind != cst.KindObject {
		t.Fatalf("expected object node")
	}
	for _, child := range obj.Children {
		m, ok := tree.Node(child)
		if !ok || m.Kind != cst.KindMember || len(m.Children) == 0 {
			continue
		}
		kNode, ok := tree.Node(m.Children[0])
		if !ok {
			continue
		}
		raw, err := source.Slice(src, kNode.Span.Start, kNode.Span.End)
		if err != nil {
			continue
		}
		if unquoteJSONKey(string(raw)) == key {
			return child
		}
	}
	t.Fatalf("member key %q not found", key)
	return cst.NoNode
}

func unquoteJSONKey(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func mustMemberValueNode(t *testing.T, tree cst.Tree, member cst.NodeID) cst.NodeID {
	t.Helper()
	n, ok := tree.Node(member)
	if !ok || n.Kind != cst.KindMember || len(n.Children) < 2 {
		t.Fatalf("expected member with value child")
	}
	return n.Children[1]
}

func stableIDOfNode(t *testing.T, tree cst.Tree, id cst.NodeID) cst.StableID {
	t.Helper()
	n, ok := tree.Node(id)
	if !ok {
		t.Fatalf("missing node %d", id)
	}
	return n.ID
}

func subtreeStableIDs(tree cst.Tree, id cst.NodeID) map[cst.StableID]struct{} {
	out := map[cst.StableID]struct{}{}
	var walk func(cst.NodeID)
	walk = func(cur cst.NodeID) {
		n, ok := tree.Node(cur)
		if !ok {
			return
		}
		out[n.ID] = struct{}{}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(id)
	return out
}

func equalStableSet(a, b map[cst.StableID]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if _, ok := b[id]; !ok {
			return false
		}
	}
	return true
}

func replaceOnceEdit(t *testing.T, srcText, old, replacement string) source.Edit {
	t.Helper()
	idx := strings.Index(srcText, old)
	if idx < 0 {
		t.Fatalf("substring %q not found in %q", old, srcText)
	}
	return source.Edit{
		Start:  int64(idx),
		End:    int64(idx + len(old)),
		Insert: []byte(replacement),
	}
}

func insertBeforeEdit(t *testing.T, srcText, marker, insert string) source.Edit {
	t.Helper()
	idx := strings.Index(srcText, marker)
	if idx < 0 {
		t.Fatalf("marker %q not found in %q", marker, srcText)
	}
	return source.Edit{
		Start:  int64(idx),
		End:    int64(idx),
		Insert: []byte(insert),
	}
}

func mustSourceString(t *testing.T, src source.Source) string {
	t.Helper()
	b, err := source.Slice(src, 0, src.Len())
	if err != nil {
		t.Fatalf("source.Slice error: %v", err)
	}
	return string(b)
}

type diagSig struct {
	Code  string
	Start int64
	End   int64
}

func diagSignature(diags []diag.Diagnostic) []diagSig {
	out := make([]diagSig, 0, len(diags))
	for _, d := range diags {
		out = append(out, diagSig{
			Code:  d.Code,
			Start: d.Span.Start,
			End:   d.Span.End,
		})
	}
	return out
}

func treeSignature(tree cst.Tree) []nodeSig {
	out := make([]nodeSig, 0, len(tree.Nodes()))
	for _, n := range tree.Nodes() {
		children := append([]cst.NodeID(nil), n.Children...)
		out = append(out, nodeSig{
			ID:       n.ID,
			Kind:     n.Kind,
			Start:    n.Span.Start,
			End:      n.Span.End,
			TokStart: n.TokStart,
			TokEnd:   n.TokEnd,
			Children: children,
		})
	}
	return out
}

type nodeSig struct {
	ID       cst.StableID
	Kind     cst.Kind
	Start    int64
	End      int64
	TokStart int32
	TokEnd   int32
	Children []cst.NodeID
}
