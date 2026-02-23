package sem

import (
	"strconv"
	"strings"
)

// Path is part of the experimental JSONKit API.
type Path []PathSegment

// PathSegment is part of the experimental JSONKit API.
type PathSegment struct {
	Key     string
	Index   int
	IsIndex bool
}

// KeySegment is part of the experimental JSONKit API.
func KeySegment(key string) PathSegment {
	return PathSegment{Key: key}
}

// IndexSegment is part of the experimental JSONKit API.
func IndexSegment(idx int) PathSegment {
	return PathSegment{Index: idx, IsIndex: true}
}

func (p Path) AppendKey(key string) Path {
	out := append(Path(nil), p...)
	out = append(out, KeySegment(key))
	return out
}

func (p Path) AppendIndex(idx int) Path {
	out := append(Path(nil), p...)
	out = append(out, IndexSegment(idx))
	return out
}

func (p Path) String() string {
	if len(p) == 0 {
		return ""
	}
	var b strings.Builder
	for _, seg := range p {
		if !seg.IsIndex {
			b.WriteByte('/')
			b.WriteString(escapePointer(seg.Key))
			continue
		}
		b.WriteByte('/')
		b.WriteString(strconv.Itoa(seg.Index))
	}
	return b.String()
}

func escapePointer(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	s = strings.ReplaceAll(s, "/", "~1")
	return s
}
