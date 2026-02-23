package incr

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// Session is part of the experimental JSONKit API.
type Session struct {
	profile profile.Profile
	src     source.Source
	tree    cst.Tree
	diags   []diag.Diagnostic
	rev     source.Revision
}

// UpdateResult is part of the experimental JSONKit API.
type UpdateResult struct {
	Tree        cst.Tree
	Diagnostics []diag.Diagnostic

	Reused   int
	Reparsed int

	Region span.Span
}

// NewSession is part of the experimental JSONKit API.
func NewSession(src source.Source, p profile.Profile) Session {
	return Session{
		profile: p,
		src:     src,
		rev:     sourceRevision(src),
	}
}

func (s Session) Profile() profile.Profile {
	return s.profile
}

func (s Session) Source() source.Source {
	return s.src
}

func (s Session) Tree() cst.Tree {
	return s.tree
}

func (s Session) Diagnostics() []diag.Diagnostic {
	return append([]diag.Diagnostic(nil), s.diags...)
}

func (s Session) Revision() source.Revision {
	return s.rev
}

func (s *Session) Parse() {
	r := parse.Parse(s.src, s.profile)
	s.tree = r.Tree
	s.diags = append([]diag.Diagnostic(nil), r.Diagnostics...)
	s.rev = sourceRevision(s.src)
}

func (s *Session) ApplyEdits(edits []source.Edit) (UpdateResult, error) {
	if s.tree.NodeCount() == 0 || s.tree.Root() == cst.NoNode {
		s.Parse()
	}
	if len(edits) == 0 {
		return UpdateResult{
			Tree:        s.tree,
			Diagnostics: append([]diag.Diagnostic(nil), s.diags...),
			Reused:      s.tree.NodeCount(),
			Reparsed:    0,
			Region:      span.New(0, 0),
		}, nil
	}

	oldSrc := s.src
	oldTree := s.tree
	oldDiags := append([]diag.Diagnostic(nil), s.diags...)

	oldEditSpan := editSpan(edits)
	containerID := chooseContainer(oldTree, oldEditSpan)
	containerNode, ok := oldTree.Node(containerID)
	if !ok {
		return UpdateResult{}, fmt.Errorf("incremental: container node %d out of range", containerID)
	}

	nextSrc, err := source.ApplyEdits(oldSrc, edits)
	if err != nil {
		return UpdateResult{}, err
	}
	s.src = nextSrc
	s.rev = sourceRevision(s.src)

	region := MapSpanForward(containerNode.Span, edits)

	// Fixed strategy: always re-lex the full updated document.
	fullLex := lex.Scan(s.src, s.profile)

	var reparsed parse.Result
	if containerNode.Kind == cst.KindDocument {
		reparsed = parse.Parse(s.src, s.profile)
	} else {
		reparsed = parse.ParseRange(s.src, s.profile, region)
	}

	subRoot := reparsed.Tree.Root()
	if containerNode.Kind != cst.KindDocument {
		subRoot = normalizeSubtreeRoot(reparsed.Tree, subRoot)
	}

	tree, reused, reparsedCount := stitchTree(
		oldTree,
		oldSrc,
		containerID,
		reparsed.Tree,
		subRoot,
		s.src,
		edits,
		fullLex.All,
	)

	diags := mergeDiagnostics(oldDiags, reparsed.Diagnostics, containerNode.Span, edits)
	s.tree = tree
	s.diags = diags

	return UpdateResult{
		Tree:        s.tree,
		Diagnostics: append([]diag.Diagnostic(nil), s.diags...),
		Reused:      reused,
		Reparsed:    reparsedCount,
		Region:      region,
	}, nil
}

func sourceRevision(src source.Source) source.Revision {
	if rs, ok := src.(source.Revisioned); ok {
		return rs.Revision()
	}
	return 0
}

func editSpan(edits []source.Edit) span.Span {
	if len(edits) == 0 {
		return span.New(0, 0)
	}
	start := edits[0].Start
	end := edits[0].End
	for _, ed := range edits[1:] {
		if ed.Start < start {
			start = ed.Start
		}
		if ed.End > end {
			end = ed.End
		}
	}
	return span.New(start, end)
}

func chooseContainer(tree cst.Tree, e span.Span) cst.NodeID {
	best := cst.NoNode
	bestLen := int64(0)
	bestStart := int64(0)

	for i := 0; i < tree.NodeCount(); i++ {
		n, ok := tree.Node(cst.NodeID(i))
		if !ok {
			continue
		}
		if !isContainerKind(n.Kind) {
			continue
		}
		if !containsSpan(n.Span, e) {
			continue
		}

		l := n.Span.Len()
		if best == cst.NoNode {
			best = cst.NodeID(i)
			bestLen = l
			bestStart = n.Span.Start
			continue
		}

		if l < bestLen ||
			(l == bestLen && (n.Span.Start < bestStart ||
				(n.Span.Start == bestStart && cst.NodeID(i) < best))) {
			best = cst.NodeID(i)
			bestLen = l
			bestStart = n.Span.Start
		}
	}

	if best != cst.NoNode {
		return best
	}

	rootID := tree.Root()
	root, ok := tree.Node(rootID)
	if ok && root.Kind == cst.KindDocument {
		return rootID
	}
	for i := 0; i < tree.NodeCount(); i++ {
		n, ok := tree.Node(cst.NodeID(i))
		if !ok {
			continue
		}
		if n.Kind == cst.KindDocument {
			return cst.NodeID(i)
		}
	}
	return rootID
}

func isContainerKind(k cst.Kind) bool {
	return k == cst.KindObject || k == cst.KindArray || k == cst.KindDocument
}

func containsSpan(container, target span.Span) bool {
	if target.Len() == 0 {
		return target.Start >= container.Start && target.Start <= container.End
	}
	return container.Start <= target.Start && container.End >= target.End
}

func normalizeSubtreeRoot(tree cst.Tree, root cst.NodeID) cst.NodeID {
	n, ok := tree.Node(root)
	if !ok {
		return root
	}
	if n.Kind != cst.KindValue || len(n.Children) == 0 {
		return root
	}
	child, ok := tree.Node(n.Children[0])
	if !ok {
		return root
	}
	if child.Kind == cst.KindObject || child.Kind == cst.KindArray || child.Kind == cst.KindDocument {
		return n.Children[0]
	}
	return root
}

func mergeDiagnostics(
	oldDiags []diag.Diagnostic,
	newDiags []diag.Diagnostic,
	replacedOld span.Span,
	edits []source.Edit,
) []diag.Diagnostic {
	out := make([]diag.Diagnostic, 0, len(oldDiags)+len(newDiags))
	for _, d := range oldDiags {
		if spansOverlapForDiag(d.Span, replacedOld) {
			continue
		}
		cp := d
		cp.Span = MapSpanForward(cp.Span, edits)
		out = append(out, cp)
	}
	out = append(out, newDiags...)

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Span.Start != out[j].Span.Start {
			return out[i].Span.Start < out[j].Span.Start
		}
		if out[i].Span.End != out[j].Span.End {
			return out[i].Span.End < out[j].Span.End
		}
		if out[i].Code != out[j].Code {
			return out[i].Code < out[j].Code
		}
		return out[i].Message < out[j].Message
	})
	return out
}

func spansOverlapForDiag(a, b span.Span) bool {
	if a.Len() == 0 {
		return a.Start >= b.Start && a.Start <= b.End
	}
	if b.Len() == 0 {
		return b.Start >= a.Start && b.Start <= a.End
	}
	return a.Start < b.End && b.Start < a.End
}

func stitchTree(
	oldTree cst.Tree,
	oldSrc source.Source,
	replaced cst.NodeID,
	newSubTree cst.Tree,
	newSubRoot cst.NodeID,
	newSrc source.Source,
	edits []source.Edit,
	newTokens []lex.Token,
) (cst.Tree, int, int) {
	out := cst.NewTree(newTokens)
	reusedCount := 0
	reparsedCount := 0

	oldMaxID := maxStableID(oldTree)
	nextID := oldMaxID + 1

	reuseLookup := buildReuseLookup(oldTree, oldSrc, replaced, edits)

	var copyNew func(id cst.NodeID) cst.NodeID
	copyNew = func(id cst.NodeID) cst.NodeID {
		n, ok := newSubTree.Node(id)
		if !ok {
			return out.NewNode(cst.KindInvalid, span.New(0, 0), 0, 0)
		}

		children := make([]cst.NodeID, 0, len(n.Children))
		for _, child := range n.Children {
			children = append(children, copyNew(child))
		}

		maybeID, reused := popReusableStableID(reuseLookup, n.Kind, n.Span, nodeText(newSrc, n.Span))
		nodeID := maybeID
		if !reused {
			nodeID = nextID
			nextID++
			reparsedCount++
		} else {
			reusedCount++
		}

		return out.AddNode(cst.Node{
			ID:       nodeID,
			Kind:     n.Kind,
			Span:     n.Span,
			TokStart: 0,
			TokEnd:   0,
			Children: children,
		})
	}

	var rebuild func(id cst.NodeID) cst.NodeID
	rebuild = func(id cst.NodeID) cst.NodeID {
		if id == replaced {
			return copyNew(newSubRoot)
		}

		n, ok := oldTree.Node(id)
		if !ok {
			return out.NewNode(cst.KindInvalid, span.New(0, 0), 0, 0)
		}

		children := make([]cst.NodeID, 0, len(n.Children))
		for _, child := range n.Children {
			children = append(children, rebuild(child))
		}

		reusedCount++
		return out.AddNode(cst.Node{
			ID:       n.ID,
			Kind:     n.Kind,
			Span:     MapSpanForward(n.Span, edits),
			TokStart: 0,
			TokEnd:   0,
			Children: children,
		})
	}

	out.SetRoot(rebuild(oldTree.Root()))
	retokenizeRanges(&out)
	return out, reusedCount, reparsedCount
}

func maxStableID(tree cst.Tree) cst.StableID {
	var max cst.StableID
	for i := 0; i < tree.NodeCount(); i++ {
		n, ok := tree.Node(cst.NodeID(i))
		if !ok {
			continue
		}
		if n.ID > max {
			max = n.ID
		}
	}
	return max
}

func buildReuseLookup(
	oldTree cst.Tree,
	oldSrc source.Source,
	replaced cst.NodeID,
	edits []source.Edit,
) map[string][]cst.StableID {
	out := map[string][]cst.StableID{}

	var walk func(id cst.NodeID)
	walk = func(id cst.NodeID) {
		n, ok := oldTree.Node(id)
		if !ok {
			return
		}

		mapped := MapSpanForward(n.Span, edits)
		key := reuseKey(n.Kind, mapped, nodeText(oldSrc, n.Span))
		out[key] = append(out[key], n.ID)

		for _, child := range n.Children {
			walk(child)
		}
	}

	walk(replaced)
	return out
}

func popReusableStableID(
	lookup map[string][]cst.StableID,
	kind cst.Kind,
	sp span.Span,
	text string,
) (cst.StableID, bool) {
	key := reuseKey(kind, sp, text)
	ids := lookup[key]
	if len(ids) == 0 {
		return 0, false
	}
	id := ids[0]
	lookup[key] = ids[1:]
	return id, true
}

func reuseKey(kind cst.Kind, sp span.Span, text string) string {
	var b strings.Builder
	b.Grow(len(text) + 64)
	b.WriteString(strconv.Itoa(int(kind)))
	b.WriteByte('|')
	b.WriteString(strconv.FormatInt(sp.Start, 10))
	b.WriteByte(':')
	b.WriteString(strconv.FormatInt(sp.End, 10))
	b.WriteByte('|')
	b.WriteString(text)
	return b.String()
}

func nodeText(src source.Source, sp span.Span) string {
	if src == nil || sp.End < sp.Start {
		return ""
	}
	b, err := source.Slice(src, sp.Start, sp.End)
	if err != nil {
		return ""
	}
	return string(b)
}

func retokenizeRanges(tree *cst.Tree) {
	toks := tree.Tokens()
	for i := 0; i < tree.NodeCount(); i++ {
		id := cst.NodeID(i)
		n, ok := tree.Node(id)
		if !ok {
			continue
		}
		s, e := tokenRangeForSpan(toks, n.Span)
		n.TokStart = s
		n.TokEnd = e
		tree.SetNode(id, n)
	}
}

func tokenRangeForSpan(tokens []lex.Token, sp span.Span) (int32, int32) {
	if len(tokens) == 0 {
		return 0, 0
	}

	start := sort.Search(len(tokens), func(i int) bool {
		return tokens[i].Span.Start >= sp.Start
	})
	end := sort.Search(len(tokens), func(i int) bool {
		return tokens[i].Span.Start >= sp.End
	})
	if end < start {
		end = start
	}
	return toTokIndex(start), toTokIndex(end)
}

func toTokIndex(i int) int32 {
	if i <= 0 {
		return 0
	}
	const max = int(^uint32(0) >> 1)
	if i > max {
		return int32(max)
	}
	return int32(i)
}
