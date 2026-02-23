package testgen

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

type valueKind uint8

const (
	valueObject valueKind = iota + 1
	valueArray
	valueString
	valueNumber
	valueBool
	valueNull
)

type value struct {
	kind    valueKind
	members []member
	elems   []value
	s       string
	n       string
	b       bool
}

type member struct {
	key string
	val value
}

type generator struct {
	p   Params
	rng *rand.Rand

	nextKey  int
	nextText int
}

func Generate(in Params) (Artifact, error) {
	p := normalizeParams(in)
	if p.Profile.ID == "" {
		return Artifact{}, fmt.Errorf("testgen: profile must be set")
	}

	g := generator{
		p:   p,
		rng: rand.New(rand.NewSource(p.Seed)),
	}

	budget := p.TargetNodes
	root := g.genValue(0, &budget)

	var sb strings.Builder
	g.renderValue(&sb, root, 0)
	text := []byte(sb.String())

	faults, withFaults := applyFaultPlan(text, p, g.rng)
	text = withFaults

	summary := summarize(root)
	summary.Bytes = len(text)

	return Artifact{
		Text: text,
		Metadata: Metadata{
			Seed:    p.Seed,
			Profile: p.Profile.ID,
			Params:  p,
			Summary: summary,
			Faults:  faults,
		},
	}, nil
}

func normalizeParams(p Params) Params {
	if p.MaxDepth < 1 {
		p.MaxDepth = 1
	}
	if p.AvgBranching < 1 {
		p.AvgBranching = 1
	}
	if p.MaxBranching < p.AvgBranching {
		p.MaxBranching = p.AvgBranching
	}
	if p.TargetNodes < 1 {
		p.TargetNodes = 1
	}
	if p.StringMin < 1 {
		p.StringMin = 1
	}
	if p.StringMax < p.StringMin {
		p.StringMax = p.StringMin
	}
	return p
}

func (g *generator) genValue(depth int, budget *int) value {
	if *budget <= 0 {
		return g.genScalar()
	}
	*budget--

	if depth >= g.p.MaxDepth {
		return g.genScalar()
	}

	if depth == 0 && g.p.TargetNodes > 1 {
		switch g.rootContainerKind() {
		case valueObject:
			return g.genObject(depth, budget)
		case valueArray:
			return g.genArray(depth, budget)
		}
	}

	switch g.pickKind(depth) {
	case valueObject:
		return g.genObject(depth, budget)
	case valueArray:
		return g.genArray(depth, budget)
	default:
		return g.genScalar()
	}
}

func (g *generator) rootContainerKind() valueKind {
	switch g.p.Shape {
	case ShapeArrayHeavy:
		return valueArray
	default:
		return valueObject
	}
}

func (g *generator) pickKind(depth int) valueKind {
	n := g.rng.Intn(100)
	switch g.p.Shape {
	case ShapeObjectHeavy:
		if n < 65 {
			return valueObject
		}
		if n < 85 {
			return valueArray
		}
		return valueString
	case ShapeArrayHeavy:
		if n < 65 {
			return valueArray
		}
		if n < 85 {
			return valueObject
		}
		return valueString
	case ShapeScalarHeavy:
		if n < 70 {
			return valueString
		}
		if n < 85 {
			return valueArray
		}
		return valueObject
	default:
		if n < 40 {
			return valueObject
		}
		if n < 75 {
			return valueArray
		}
		return valueString
	}
}

func (g *generator) genObject(depth int, budget *int) value {
	count := g.branchCount()
	members := make([]member, 0, count)
	for i := 0; i < count; i++ {
		k := g.nextKeyName()
		v := g.genValue(depth+1, budget)
		members = append(members, member{key: k, val: v})
	}
	return value{
		kind:    valueObject,
		members: members,
	}
}

func (g *generator) genArray(depth int, budget *int) value {
	count := g.branchCount()
	elems := make([]value, 0, count)
	for i := 0; i < count; i++ {
		elems = append(elems, g.genValue(depth+1, budget))
	}
	return value{
		kind:  valueArray,
		elems: elems,
	}
}

func (g *generator) genScalar() value {
	n := g.rng.Intn(100)
	switch {
	case n < 45:
		return value{kind: valueString, s: g.nextTextValue()}
	case n < 75:
		return value{kind: valueNumber, n: g.nextNumber()}
	case n < 90:
		return value{kind: valueBool, b: g.rng.Intn(2) == 0}
	default:
		return value{kind: valueNull}
	}
}

func (g *generator) branchCount() int {
	min := 1
	max := g.p.MaxBranching
	if max < min {
		max = min
	}
	span := max - min + 1
	if span <= 1 {
		return min
	}
	center := g.p.AvgBranching
	if center < min {
		center = min
	}
	if center > max {
		center = max
	}

	off := g.rng.Intn(3) - 1
	n := center + off
	if n < min {
		n = min
	}
	if n > max {
		n = max
	}
	return n
}

func (g *generator) nextKeyName() string {
	g.nextKey++
	return "k" + strconv.Itoa(g.nextKey)
}

func (g *generator) nextTextValue() string {
	g.nextText++
	base := "v" + strconv.Itoa(g.nextText)
	target := g.p.StringMin
	if g.p.StringMax > g.p.StringMin {
		target += g.rng.Intn(g.p.StringMax - g.p.StringMin + 1)
	}
	if len(base) >= target {
		return base[:target]
	}
	return base + strings.Repeat("x", target-len(base))
}

func (g *generator) nextNumber() string {
	v := g.rng.Int63n(1_000_000)
	if g.rng.Intn(5) == 0 {
		return strconv.FormatInt(v, 10) + "." + strconv.Itoa(g.rng.Intn(100))
	}
	return strconv.FormatInt(v, 10)
}

func (g *generator) renderValue(sb *strings.Builder, v value, depth int) {
	switch v.kind {
	case valueObject:
		g.renderObject(sb, v, depth)
	case valueArray:
		g.renderArray(sb, v, depth)
	case valueString:
		if g.useSingleQuote(depth) {
			sb.WriteByte('\'')
			sb.WriteString(v.s)
			sb.WriteByte('\'')
		} else {
			sb.WriteByte('"')
			sb.WriteString(v.s)
			sb.WriteByte('"')
		}
	case valueNumber:
		sb.WriteString(v.n)
	case valueBool:
		if v.b {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	default:
		sb.WriteString("null")
	}
}

func (g *generator) renderObject(sb *strings.Builder, v value, depth int) {
	sb.WriteByte('{')
	for i, m := range v.members {
		if i > 0 {
			sb.WriteByte(',')
		}
		g.maybeTrivia(sb, depth+1, i)
		g.renderKey(sb, m.key, i)
		sb.WriteByte(':')
		g.maybeSpace(sb)
		g.renderValue(sb, m.val, depth+1)
		g.maybeTrailingComment(sb, depth+1, i)
	}
	if len(v.members) > 0 && g.p.EmitTrailingCommas && g.p.Profile.Has(profile.FeatureTrailingCommas) {
		sb.WriteByte(',')
	}
	sb.WriteByte('}')
}

func (g *generator) renderArray(sb *strings.Builder, v value, depth int) {
	sb.WriteByte('[')
	for i, el := range v.elems {
		if i > 0 {
			sb.WriteByte(',')
		}
		g.maybeTrivia(sb, depth+1, i)
		g.renderValue(sb, el, depth+1)
		g.maybeTrailingComment(sb, depth+1, i)
	}
	if len(v.elems) > 0 && g.p.EmitTrailingCommas && g.p.Profile.Has(profile.FeatureTrailingCommas) {
		sb.WriteByte(',')
	}
	sb.WriteByte(']')
}

func (g *generator) renderKey(sb *strings.Builder, key string, index int) {
	if g.p.Profile.Has(profile.FeatureUnquotedKeys) && index%2 == 1 {
		sb.WriteString(key)
		return
	}
	sb.WriteByte('"')
	sb.WriteString(key)
	sb.WriteByte('"')
}

func (g *generator) useSingleQuote(depth int) bool {
	return g.p.Profile.Has(profile.FeatureSingleQuotes) && depth%2 == 1
}

func (g *generator) maybeSpace(sb *strings.Builder) {
	if !g.p.EmitWhitespace {
		return
	}
	if g.rng.Intn(2) == 0 {
		sb.WriteByte(' ')
	}
}

func (g *generator) maybeTrivia(sb *strings.Builder, depth, index int) {
	if !g.p.EmitWhitespace {
		return
	}
	if depth%2 == 0 {
		sb.WriteByte(' ')
		return
	}
	sb.WriteByte('\n')
	for i := 0; i < depth; i++ {
		sb.WriteString("  ")
	}
	if g.p.EmitComments && g.p.Profile.Has(profile.FeatureLineComments) && index%3 == 1 {
		sb.WriteString("// g")
		sb.WriteString(strconv.Itoa(depth))
		sb.WriteByte('\n')
		for i := 0; i < depth; i++ {
			sb.WriteString("  ")
		}
	}
	if g.p.EmitComments && g.p.Profile.Has(profile.FeatureBlockComments) && index%3 == 2 {
		sb.WriteString("/* g")
		sb.WriteString(strconv.Itoa(depth))
		sb.WriteString(" */ ")
	}
}

func (g *generator) maybeTrailingComment(sb *strings.Builder, depth, index int) {
	if !g.p.EmitComments {
		return
	}
	if !g.p.Profile.Has(profile.FeatureBlockComments) {
		return
	}
	if index%4 != 0 {
		return
	}
	sb.WriteString("/*t")
	sb.WriteString(strconv.Itoa(depth))
	sb.WriteString("*/")
}

func summarize(root value) Summary {
	var s Summary
	var walk func(v value, depth int)
	walk = func(v value, depth int) {
		s.TotalNodes++
		if depth > s.MaxDepth {
			s.MaxDepth = depth
		}
		switch v.kind {
		case valueObject:
			s.Objects++
			s.Members += len(v.members)
			for _, m := range v.members {
				walk(m.val, depth+1)
			}
		case valueArray:
			s.Arrays++
			for _, el := range v.elems {
				walk(el, depth+1)
			}
		default:
			s.Scalars++
		}
	}
	walk(root, 0)
	return s
}
