package incr

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

//go:noinline
func callSessionProfile(v interface{ Profile() profile.Profile }) profile.Profile { return v.Profile() }

//go:noinline
func callSessionSource(v interface{ Source() source.Source }) source.Source { return v.Source() }

//go:noinline
func callSessionRevision(v interface{ Revision() source.Revision }) source.Revision {
	return v.Revision()
}

//go:noinline
func callSourceRevision(src source.Source) source.Revision { return sourceRevision(src) }

func TestSessionGettersAndRevision(t *testing.T) {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		t.Fatalf("missing strict profile")
	}
	src := source.NewBytes("x.json", []byte(`{"a":1}`))
	s := NewSession(src, p)

	var view interface {
		Profile() profile.Profile
		Source() source.Source
		Revision() source.Revision
	} = s
	if callSessionProfile(view).ID != profile.ProfileStrict {
		t.Fatalf("unexpected profile id: %s", callSessionProfile(view).ID)
	}
	if callSessionSource(view).Name() != "x.json" {
		t.Fatalf("unexpected source name: %q", callSessionSource(view).Name())
	}
	if callSessionRevision(view) != src.Revision() {
		t.Fatalf("unexpected revision: got=%d want=%d", callSessionRevision(view), src.Revision())
	}

	if got := callSourceRevision(&struct{ source.Source }{Source: source.NewBytes("y.json", []byte("[]"))}); got != 0 {
		t.Fatalf("non-revisioned sourceRevision should be 0, got %d", got)
	}
}

func TestSessionHelperBranches(t *testing.T) {
	if !spansOverlapForDiag(span.New(5, 5), span.New(1, 5)) {
		t.Fatalf("zero-length left span should overlap boundary point")
	}
	if !spansOverlapForDiag(span.New(1, 5), span.New(5, 5)) {
		t.Fatalf("zero-length right span should overlap boundary point")
	}

	tree := cst.NewTree(nil)
	prim := tree.NewNode(cst.KindNumber, span.New(0, 1), 0, 1)
	val := tree.NewNode(cst.KindValue, span.New(0, 1), 0, 1, prim)
	if got := normalizeSubtreeRoot(tree, val); got != val {
		t.Fatalf("non-container child should keep original root")
	}
	if got := normalizeSubtreeRoot(tree, cst.NodeID(999)); got != cst.NodeID(999) {
		t.Fatalf("invalid node id should round-trip unchanged")
	}
}
