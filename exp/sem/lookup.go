package sem

func (v Value) Lookup(path Path) (Value, bool) {
	cur := v
	for _, seg := range path {
		if !seg.IsIndex {
			if cur.Kind != KindObject {
				return Value{}, false
			}
			found := false
			for _, m := range cur.Object {
				if m.Key == seg.Key {
					cur = m.Value
					found = true
					break
				}
			}
			if !found {
				return Value{}, false
			}
			continue
		}

		if cur.Kind != KindArray {
			return Value{}, false
		}
		idx := seg.Index
		if idx < 0 || idx >= len(cur.Array) {
			return Value{}, false
		}
		cur = cur.Array[idx]
	}
	return cur, true
}
