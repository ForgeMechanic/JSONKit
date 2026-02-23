package sem

import (
	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

const (
	diagInvalidRoot      = "SEM_INVALID_ROOT"
	diagInvalidNodeRef   = "SEM_INVALID_NODE_REF"
	diagMissingChild     = "SEM_MISSING_CHILD"
	diagInvalidMemberKey = "SEM_INVALID_MEMBER_KEY"
	diagSourceRead       = "SEM_SOURCE_READ"
)

// Result is part of the experimental JSONKit API.
type Result struct {
	Root        Value
	Diagnostics []diag.Diagnostic
}

// ProjectOptions is part of the experimental JSONKit API.
type ProjectOptions struct {
	IncludePaths       bool
	IncludeDiagnostics bool
}

// Project is part of the experimental JSONKit API.
func Project(src source.Source, tree cst.Tree) Result {
	return ProjectWithOptions(src, tree, ProjectOptions{
		IncludePaths:       true,
		IncludeDiagnostics: true,
	})
}

// ProjectWithOptions is part of the experimental JSONKit API.
func ProjectWithOptions(src source.Source, tree cst.Tree, opts ProjectOptions) Result {
	p := projector{
		src:                src,
		tree:               tree,
		diags:              make([]diag.Diagnostic, 0, tree.NodeCount()/4+1),
		includePaths:       opts.IncludePaths,
		includeDiagnostics: opts.IncludeDiagnostics,
	}
	root := p.projectRoot()
	return Result{
		Root:        root,
		Diagnostics: p.diags,
	}
}

type projector struct {
	src                source.Source
	tree               cst.Tree
	diags              []diag.Diagnostic
	includePaths       bool
	includeDiagnostics bool
}

func (p *projector) projectRoot() Value {
	rootID := p.tree.Root()
	if rootID == cst.NoNode {
		return p.invalidValue(span.New(0, 0), nil, diagInvalidRoot, "missing root node")
	}
	rootNode, ok := p.tree.Node(rootID)
	if !ok {
		return p.invalidValue(span.New(0, 0), nil, diagInvalidNodeRef, "root node id out of range")
	}

	if rootNode.Kind == cst.KindDocument {
		if len(rootNode.Children) == 0 {
			return p.invalidValue(rootNode.Span, nil, diagMissingChild, "document node has no value child")
		}
		return p.projectNode(rootNode.Children[0], nil)
	}

	return p.projectNode(rootID, nil)
}

func (p *projector) projectNode(id cst.NodeID, path Path) Value {
	n, ok := p.tree.Node(id)
	if !ok {
		return p.invalidValue(span.New(0, 0), path, diagInvalidNodeRef, "node id out of range")
	}

	switch n.Kind {
	case cst.KindValue:
		if len(n.Children) == 0 {
			return p.invalidValue(n.Span, path, diagMissingChild, "value node has no child")
		}
		v := p.projectNode(n.Children[0], path)
		if n.Span.Len() > 0 {
			v.Span = n.Span
		}
		return v
	case cst.KindObject:
		return p.projectObject(n, path)
	case cst.KindArray:
		return p.projectArray(n, path)
	case cst.KindString:
		return Value{
			Kind:   KindString,
			String: stripQuotes(p.firstTokenRaw(n, lex.KindString)),
			Span:   n.Span,
			Path:   p.projectedPath(path),
		}
	case cst.KindNumber:
		return Value{
			Kind:   KindNumber,
			Number: p.firstTokenRaw(n, lex.KindNumber),
			Span:   n.Span,
			Path:   p.projectedPath(path),
		}
	case cst.KindTrue:
		return Value{
			Kind: KindBool,
			Bool: true,
			Span: n.Span,
			Path: p.projectedPath(path),
		}
	case cst.KindFalse:
		return Value{
			Kind: KindBool,
			Bool: false,
			Span: n.Span,
			Path: p.projectedPath(path),
		}
	case cst.KindNull:
		return Value{
			Kind: KindNull,
			Span: n.Span,
			Path: p.projectedPath(path),
		}
	case cst.KindInvalid, cst.KindIdentifier, cst.KindMember:
		return p.invalidValue(n.Span, path, "", "")
	default:
		return p.invalidValue(n.Span, path, "", "")
	}
}

func (p *projector) projectObject(n cst.Node, path Path) Value {
	out := Value{
		Kind:   KindObject,
		Span:   n.Span,
		Path:   p.projectedPath(path),
		Object: make([]Member, 0, len(n.Children)),
	}

	for _, child := range n.Children {
		member := p.projectMember(child, path)
		out.Object = append(out.Object, member)
	}
	return out
}

func (p *projector) projectMember(id cst.NodeID, parentPath Path) Member {
	n, ok := p.tree.Node(id)
	if !ok {
		val := p.invalidValue(span.New(0, 0), parentPath.AppendKey(""), diagInvalidNodeRef, "member node id out of range")
		return Member{
			Key:     "",
			KeySpan: span.New(0, 0),
			Value:   val,
			Span:    val.Span,
		}
	}

	key := ""
	keySpan := n.Span

	if len(n.Children) > 0 {
		keyNode, ok := p.tree.Node(n.Children[0])
		if ok {
			keySpan = keyNode.Span
			switch keyNode.Kind {
			case cst.KindString:
				key = stripQuotes(p.firstTokenRaw(keyNode, lex.KindString))
			case cst.KindIdentifier:
				key = p.firstTokenRaw(keyNode, lex.KindIdentifier)
			default:
				p.addDiag(diagInvalidMemberKey, "invalid member key node", keyNode.Span)
			}
		}
	}

	memberPath := p.pathWithKey(parentPath, key)
	var value Value
	if len(n.Children) > 1 {
		value = p.projectNode(n.Children[1], memberPath)
	} else {
		value = p.invalidValue(n.Span, memberPath, diagMissingChild, "member node missing value")
	}

	return Member{
		Key:     key,
		KeySpan: keySpan,
		Value:   value,
		Span:    n.Span,
	}
}

func (p *projector) projectArray(n cst.Node, path Path) Value {
	out := Value{
		Kind:  KindArray,
		Span:  n.Span,
		Path:  p.projectedPath(path),
		Array: make([]Value, 0, len(n.Children)),
	}

	for i, child := range n.Children {
		childPath := p.pathWithIndex(path, i)
		out.Array = append(out.Array, p.projectNode(child, childPath))
	}
	return out
}

func (p *projector) invalidValue(sp span.Span, path Path, code, msg string) Value {
	if code != "" {
		p.addDiag(code, msg, sp)
	}
	return Value{
		Kind: KindInvalid,
		Span: sp,
		Path: p.projectedPath(path),
	}
}

func (p *projector) addDiag(code, msg string, sp span.Span) {
	if !p.includeDiagnostics {
		return
	}
	p.diags = append(p.diags, diag.New(code, msg, diag.SeverityError, sp))
}

func (p *projector) projectedPath(path Path) Path {
	if !p.includePaths {
		return nil
	}
	return clonePath(path)
}

func (p *projector) pathWithKey(path Path, key string) Path {
	if !p.includePaths {
		return nil
	}
	return pathWithKey(path, key)
}

func (p *projector) pathWithIndex(path Path, idx int) Path {
	if !p.includePaths {
		return nil
	}
	return pathWithIndex(path, idx)
}

func (p *projector) firstTokenRaw(n cst.Node, preferred lex.Kind) string {
	toks := p.tree.Tokens()
	start := int(n.TokStart)
	end := int(n.TokEnd)
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if end > len(toks) {
		end = len(toks)
	}

	for i := start; i < end; i++ {
		tok := toks[i]
		if tok.Kind == preferred {
			s, err := lex.RawString(p.src, tok)
			if err == nil {
				return s
			}
			p.addDiag(diagSourceRead, "failed to read token text", tok.Span)
			return ""
		}
	}
	for i := start; i < end; i++ {
		tok := toks[i]
		if tok.Kind == lex.KindWhitespace || tok.Kind == lex.KindLineComment || tok.Kind == lex.KindBlockComment || tok.Kind == lex.KindEOF {
			continue
		}
		s, err := lex.RawString(p.src, tok)
		if err == nil {
			return s
		}
		p.addDiag(diagSourceRead, "failed to read token text", tok.Span)
		return ""
	}
	return ""
}

func stripQuotes(s string) string {
	if len(s) < 2 {
		return s
	}
	first := s[0]
	last := s[len(s)-1]
	if (first == '"' || first == '\'') && last == first {
		return s[1 : len(s)-1]
	}
	return s
}

func clonePath(pth Path) Path {
	if len(pth) == 0 {
		return nil
	}
	out := make(Path, len(pth))
	copy(out, pth)
	return out
}

func pathWithKey(path Path, key string) Path {
	return append(path, KeySegment(key))
}

func pathWithIndex(path Path, idx int) Path {
	return append(path, IndexSegment(idx))
}
