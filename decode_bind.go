package jsonkit

import (
	"encoding"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/forgemechanic/jsonkit/exp/sem"
	"github.com/forgemechanic/jsonkit/exp/span"
)

var errUnsupportedBinding = errors.New("jsonkit decode: unsupported binding target")

var byteSliceType = reflect.TypeOf([]byte(nil))
var jsonNumberType = reflect.TypeOf(json.Number(""))
var jsonUnmarshalerType = reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
var textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
var structFieldCache sync.Map
var customUnmarshalTypeCache sync.Map
var nativeBindableTypeCache sync.Map

type structFieldIndex struct {
	exact  map[string]int
	fields []structFieldName
}

type structFieldName struct {
	name         string
	path         []int
	stringOption bool
}

type structFieldCandidate struct {
	name         string
	path         []int
	depth        int
	tagged       bool
	stringOption bool
}

type structFieldBinding struct {
	value        reflect.Value
	stringOption bool
}

type jsonFieldTag struct {
	name         string
	skip         bool
	stringOption bool
	explicitName bool
	hasTag       bool
}

func bindSemanticValue(dst any, root sem.Value, cfg decodeConfig) error {
	if err := validateUnmarshalTarget(dst); err != nil {
		return err
	}
	rv := reflect.ValueOf(dst).Elem()
	return bindInto(rv, root, cfg)
}

func bindInto(dst reflect.Value, src sem.Value, cfg decodeConfig) error {
	if !dst.IsValid() {
		return errUnsupportedBinding
	}
	if typeHasCustomUnmarshaler(dst.Type()) {
		return errUnsupportedBinding
	}

	if dst.Kind() == reflect.Pointer {
		if src.Kind == sem.KindNull {
			dst.SetZero()
			return nil
		}
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return bindInto(dst.Elem(), src, cfg)
	}

	if dst.Kind() == reflect.Interface {
		if dst.NumMethod() != 0 {
			return unmarshalTypeError(src, dst.Type())
		}
		v, err := semanticValueToAny(src, cfg.useNumber)
		if err != nil {
			return err
		}
		if v == nil {
			dst.SetZero()
			return nil
		}
		dst.Set(reflect.ValueOf(v))
		return nil
	}

	switch src.Kind {
	case sem.KindNull:
		return bindNull(dst)
	case sem.KindBool:
		return bindBool(dst, src.Bool)
	case sem.KindString:
		return bindString(dst, src.String, src.Span)
	case sem.KindNumber:
		return bindNumber(dst, src.Number, src.Span)
	case sem.KindArray:
		return bindArray(dst, src.Array, cfg, src.Span)
	case sem.KindObject:
		return bindObject(dst, src.Object, cfg, src.Span)
	default:
		return fmt.Errorf("jsonkit decode: invalid semantic value kind %d", src.Kind)
	}
}

func typeHasCustomUnmarshaler(t reflect.Type) bool {
	if cached, ok := customUnmarshalTypeCache.Load(t); ok {
		return cached.(bool)
	}
	has := t.Implements(jsonUnmarshalerType) || t.Implements(textUnmarshalerType)
	if !has && t.Kind() != reflect.Pointer {
		pt := reflect.PointerTo(t)
		has = pt.Implements(jsonUnmarshalerType) || pt.Implements(textUnmarshalerType)
	}
	actual, _ := customUnmarshalTypeCache.LoadOrStore(t, has)
	return actual.(bool)
}

func typeIsNativeBindable(t reflect.Type) bool {
	if cached, ok := nativeBindableTypeCache.Load(t); ok {
		return cached.(bool)
	}
	seen := make(map[reflect.Type]bool)
	ok := typeIsNativeBindableRec(t, seen)
	actual, _ := nativeBindableTypeCache.LoadOrStore(t, ok)
	return actual.(bool)
}

func typeIsNativeBindableRec(t reflect.Type, seen map[reflect.Type]bool) bool {
	if t == nil {
		return false
	}
	if seen[t] {
		return true
	}
	seen[t] = true

	if typeHasCustomUnmarshaler(t) {
		return false
	}

	switch t.Kind() {
	case reflect.Pointer:
		return typeIsNativeBindableRec(t.Elem(), seen)
	case reflect.Bool, reflect.String:
		return true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	case reflect.Float32, reflect.Float64:
		return true
	case reflect.Interface:
		return true
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			sf := t.Field(i)
			if !sf.IsExported() {
				continue
			}
			tag := parseJSONFieldTag(sf)
			if tag.skip {
				continue
			}
			ft := sf.Type
			if sf.Anonymous && !tag.explicitName {
				promoted := ft
				if promoted.Kind() == reflect.Pointer {
					promoted = promoted.Elem()
				}
				if promoted.Kind() == reflect.Struct && !typeHasCustomUnmarshaler(ft) {
					if !typeIsNativeBindableRec(promoted, seen) {
						return false
					}
					continue
				}
			}
			if !typeIsNativeBindableRec(ft, seen) {
				return false
			}
		}
		return true
	case reflect.Slice, reflect.Array:
		return typeIsNativeBindableRec(t.Elem(), seen)
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return false
		}
		return typeIsNativeBindableRec(t.Elem(), seen)
	default:
		return false
	}
}

func bindNull(dst reflect.Value) error {
	switch dst.Kind() {
	case reflect.Map, reflect.Slice, reflect.Interface:
		dst.SetZero()
		return nil
	default:
		// For scalar destinations keep existing zero/default value.
		return nil
	}
}

func bindBool(dst reflect.Value, v bool) error {
	if dst.Kind() != reflect.Bool {
		return unmarshalTypeErrorForKind("bool", dst.Type())
	}
	dst.SetBool(v)
	return nil
}

func bindString(dst reflect.Value, s string, sp span.Span) error {
	if dst.Kind() == reflect.Slice && dst.Type().Elem().Kind() == reflect.Uint8 {
		decoded, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return err
		}
		if dst.Type() == byteSliceType {
			dst.SetBytes(decoded)
			return nil
		}
		out := reflect.MakeSlice(dst.Type(), len(decoded), len(decoded))
		reflect.Copy(out, reflect.ValueOf(decoded))
		dst.Set(out)
		return nil
	}
	if dst.Kind() != reflect.String {
		return &json.UnmarshalTypeError{
			Value:  "string",
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
	dst.SetString(s)
	return nil
}

func bindNumber(dst reflect.Value, num string, sp span.Span) error {
	if dst.Type() == jsonNumberType {
		dst.SetString(num)
		return nil
	}

	switch dst.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(num, 10, dst.Type().Bits())
		if err != nil {
			return &json.UnmarshalTypeError{
				Value:  "number " + num,
				Type:   dst.Type(),
				Offset: offsetForSpan(sp),
			}
		}
		dst.SetInt(i)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u, err := strconv.ParseUint(num, 10, dst.Type().Bits())
		if err != nil {
			return &json.UnmarshalTypeError{
				Value:  "number " + num,
				Type:   dst.Type(),
				Offset: offsetForSpan(sp),
			}
		}
		dst.SetUint(u)
		return nil
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(num, dst.Type().Bits())
		if err != nil {
			return &json.UnmarshalTypeError{
				Value:  "number " + num,
				Type:   dst.Type(),
				Offset: offsetForSpan(sp),
			}
		}
		dst.SetFloat(f)
		return nil
	default:
		return &json.UnmarshalTypeError{
			Value:  "number " + num,
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
}

func bindArray(dst reflect.Value, src []sem.Value, cfg decodeConfig, sp span.Span) error {
	switch dst.Kind() {
	case reflect.Slice:
		var out reflect.Value
		if dst.Cap() >= len(src) {
			out = dst.Slice(0, len(src))
		} else {
			out = reflect.MakeSlice(dst.Type(), len(src), len(src))
		}
		for i := range src {
			if err := bindInto(out.Index(i), src[i], cfg); err != nil {
				return err
			}
		}
		dst.Set(out)
		return nil
	case reflect.Array:
		limit := len(src)
		if limit > dst.Len() {
			limit = dst.Len()
		}
		for i := 0; i < limit; i++ {
			if err := bindInto(dst.Index(i), src[i], cfg); err != nil {
				return err
			}
		}
		return nil
	default:
		return &json.UnmarshalTypeError{
			Value:  "array",
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
}

func bindObject(dst reflect.Value, src []sem.Member, cfg decodeConfig, sp span.Span) error {
	switch dst.Kind() {
	case reflect.Map:
		return bindObjectToMap(dst, src, cfg, sp)
	case reflect.Struct:
		return bindObjectToStruct(dst, src, cfg)
	default:
		return &json.UnmarshalTypeError{
			Value:  "object",
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
}

func bindObjectToMap(dst reflect.Value, src []sem.Member, cfg decodeConfig, sp span.Span) error {
	if dst.Type().Key().Kind() != reflect.String {
		return errUnsupportedBinding
	}
	if dst.IsNil() {
		dst.Set(reflect.MakeMapWithSize(dst.Type(), len(src)))
	}
	elemType := dst.Type().Elem()
	for _, m := range src {
		elem := reflect.New(elemType).Elem()
		if err := bindInto(elem, m.Value, cfg); err != nil {
			return err
		}
		dst.SetMapIndex(reflect.ValueOf(m.Key), elem)
	}
	return nil
}

func bindObjectToStruct(dst reflect.Value, src []sem.Member, cfg decodeConfig) error {
	t := dst.Type()
	index := cachedStructFieldIndex(t)
	for _, m := range src {
		field, ok := lookupStructField(dst, index, m.Key)
		if !ok {
			if cfg.disallowUnknownFields {
				return errUnknownField(m.Key)
			}
			continue
		}
		var err error
		if field.stringOption {
			err = bindIntoStringTagged(field.value, m.Value, cfg)
		} else {
			err = bindInto(field.value, m.Value, cfg)
		}
		if err != nil {
			return annotateFieldError(err, dst.Type(), m.Key)
		}
	}
	return nil
}

func cachedStructFieldIndex(t reflect.Type) structFieldIndex {
	if cached, ok := structFieldCache.Load(t); ok {
		return cached.(structFieldIndex)
	}

	candidates := make([]structFieldCandidate, 0, t.NumField())
	collectStructFieldCandidates(t, nil, 0, make(map[reflect.Type]bool), &candidates)
	selected := selectDominantFields(candidates)

	index := structFieldIndex{
		exact:  make(map[string]int, len(selected)),
		fields: make([]structFieldName, 0, len(selected)),
	}
	for _, c := range selected {
		f := structFieldName{
			name:         c.name,
			path:         append([]int(nil), c.path...),
			stringOption: c.stringOption,
		}
		pos := len(index.fields)
		index.fields = append(index.fields, f)
		index.exact[f.name] = pos
	}
	actual, _ := structFieldCache.LoadOrStore(t, index)
	return actual.(structFieldIndex)
}

func collectStructFieldCandidates(t reflect.Type, path []int, depth int, seen map[reflect.Type]bool, out *[]structFieldCandidate) {
	if seen[t] {
		return
	}
	seen[t] = true
	defer delete(seen, t)

	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		tag := parseJSONFieldTag(sf)
		if tag.skip {
			continue
		}
		nextPath := appendPath(path, i)
		ft := sf.Type
		if sf.Anonymous && !tag.explicitName {
			promoted := ft
			if promoted.Kind() == reflect.Pointer {
				promoted = promoted.Elem()
			}
			if promoted.Kind() == reflect.Struct && !typeHasCustomUnmarshaler(ft) {
				collectStructFieldCandidates(promoted, nextPath, depth+1, seen, out)
				continue
			}
		}
		*out = append(*out, structFieldCandidate{
			name:         tag.name,
			path:         nextPath,
			depth:        depth,
			tagged:       tag.hasTag,
			stringOption: tag.stringOption && supportsStringTagBinding(ft),
		})
	}
}

func selectDominantFields(candidates []structFieldCandidate) []structFieldCandidate {
	if len(candidates) == 0 {
		return nil
	}
	byName := make(map[string][]int, len(candidates))
	for i, c := range candidates {
		byName[c.name] = append(byName[c.name], i)
	}
	winner := make(map[string]int, len(byName))
	for name, group := range byName {
		minDepth := candidates[group[0]].depth
		for _, idx := range group[1:] {
			if d := candidates[idx].depth; d < minDepth {
				minDepth = d
			}
		}
		sameDepth := make([]int, 0, len(group))
		for _, idx := range group {
			if candidates[idx].depth == minDepth {
				sameDepth = append(sameDepth, idx)
			}
		}
		hasTagged := false
		for _, idx := range sameDepth {
			if candidates[idx].tagged {
				hasTagged = true
				break
			}
		}
		dominant := sameDepth
		if hasTagged {
			dominant = dominant[:0]
			for _, idx := range sameDepth {
				if candidates[idx].tagged {
					dominant = append(dominant, idx)
				}
			}
		}
		if len(dominant) == 1 {
			winner[name] = dominant[0]
		}
	}
	out := make([]structFieldCandidate, 0, len(winner))
	for i, c := range candidates {
		if w, ok := winner[c.name]; ok && w == i {
			out = append(out, c)
		}
	}
	return out
}

func appendPath(path []int, idx int) []int {
	next := make([]int, len(path)+1)
	copy(next, path)
	next[len(path)] = idx
	return next
}

func lookupStructField(dst reflect.Value, index structFieldIndex, key string) (structFieldBinding, bool) {
	if i, ok := index.exact[key]; ok {
		return lookupStructFieldByIndex(dst, index.fields[i])
	}
	for _, f := range index.fields {
		if strings.EqualFold(key, f.name) {
			return lookupStructFieldByIndex(dst, f)
		}
	}
	return structFieldBinding{}, false
}

func lookupStructFieldByIndex(dst reflect.Value, f structFieldName) (structFieldBinding, bool) {
	cur := dst
	for i, idx := range f.path {
		field := cur.Field(idx)
		if i < len(f.path)-1 {
			if field.Kind() == reflect.Pointer {
				if field.IsNil() {
					if !field.CanSet() {
						return structFieldBinding{}, false
					}
					field.Set(reflect.New(field.Type().Elem()))
				}
				field = field.Elem()
			}
			if field.Kind() != reflect.Struct {
				return structFieldBinding{}, false
			}
			cur = field
			continue
		}
		if !field.CanSet() {
			return structFieldBinding{}, false
		}
		return structFieldBinding{
			value:        field,
			stringOption: f.stringOption,
		}, true
	}
	return structFieldBinding{}, false
}

func parseJSONFieldTag(sf reflect.StructField) jsonFieldTag {
	tag := sf.Tag.Get("json")
	if tag == "-" {
		return jsonFieldTag{skip: true}
	}
	hasTag := tag != ""
	namePart := tag
	opts := ""
	if idx := strings.IndexByte(tag, ','); idx >= 0 {
		namePart = tag[:idx]
		opts = tag[idx+1:]
	}
	name := sf.Name
	explicitName := false
	if namePart != "" {
		name = namePart
		explicitName = true
	}
	stringOption := false
	for opts != "" {
		opt := opts
		if idx := strings.IndexByte(opts, ','); idx >= 0 {
			opt = opts[:idx]
			opts = opts[idx+1:]
		} else {
			opts = ""
		}
		if opt == "string" {
			stringOption = true
		}
	}
	return jsonFieldTag{
		name:         name,
		stringOption: stringOption,
		explicitName: explicitName,
		hasTag:       hasTag,
	}
}

func supportsStringTagBinding(t reflect.Type) bool {
	if t == nil {
		return false
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
		if t == nil {
			return false
		}
	}
	if t == jsonNumberType {
		return true
	}
	switch t.Kind() {
	case reflect.Bool:
		return true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	case reflect.Float32, reflect.Float64:
		return true
	case reflect.String:
		return true
	default:
		return false
	}
}

func bindIntoStringTagged(dst reflect.Value, src sem.Value, cfg decodeConfig) error {
	if !supportsStringTagBinding(dst.Type()) {
		return bindInto(dst, src, cfg)
	}
	switch src.Kind {
	case sem.KindNull:
		if dst.Kind() == reflect.Pointer {
			dst.SetZero()
		}
		return nil
	case sem.KindString:
		return decodeStringTaggedValue(dst, src.String)
	default:
		return invalidUseStringTagUnquoted(dst.Type())
	}
}

func decodeStringTaggedValue(dst reflect.Value, quoted string) error {
	target, base := stringTaggedTarget(dst)
	if base == jsonNumberType {
		if end, ok := scanStrictJSONNumber([]byte(quoted), 0); !ok || end != len(quoted) {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetString(quoted)
		return nil
	}

	switch base.Kind() {
	case reflect.Bool:
		var parsed bool
		switch quoted {
		case "true":
			parsed = true
		case "false":
			parsed = false
		default:
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetBool(parsed)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if end, ok := scanStrictJSONNumber([]byte(quoted), 0); !ok || end != len(quoted) {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		parsed, err := strconv.ParseInt(quoted, 10, base.Bits())
		if err != nil {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetInt(parsed)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if end, ok := scanStrictJSONNumber([]byte(quoted), 0); !ok || end != len(quoted) {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		parsed, err := strconv.ParseUint(quoted, 10, base.Bits())
		if err != nil {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetUint(parsed)
		return nil
	case reflect.Float32, reflect.Float64:
		if end, ok := scanStrictJSONNumber([]byte(quoted), 0); !ok || end != len(quoted) {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		parsed, err := strconv.ParseFloat(quoted, base.Bits())
		if err != nil {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetFloat(parsed)
		return nil
	case reflect.String:
		if len(quoted) < 2 || quoted[0] != '"' || quoted[len(quoted)-1] != '"' {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		parsed, err := strconv.Unquote(quoted)
		if err != nil {
			return invalidUseStringTagValue(quoted, dst.Type())
		}
		target.SetString(parsed)
		return nil
	default:
		return invalidUseStringTagValue(quoted, dst.Type())
	}
}

func stringTaggedTarget(dst reflect.Value) (reflect.Value, reflect.Type) {
	target := dst
	for target.Kind() == reflect.Pointer {
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}
	return target, target.Type()
}

func invalidUseStringTagUnquoted(t reflect.Type) error {
	return fmt.Errorf("json: invalid use of ,string struct tag, trying to unmarshal unquoted value into %s", t.String())
}

func invalidUseStringTagValue(v string, t reflect.Type) error {
	return fmt.Errorf("json: invalid use of ,string struct tag, trying to unmarshal %q into %s", v, t.String())
}

func errUnknownField(name string) error {
	return fmt.Errorf("json: unknown field %q", name)
}

func annotateFieldError(err error, structType reflect.Type, key string) error {
	var ute *json.UnmarshalTypeError
	if !errors.As(err, &ute) {
		return err
	}
	if ute.Struct == "" {
		ute.Struct = structType.Name()
	}
	if ute.Field == "" {
		ute.Field = key
	} else {
		ute.Field = key + "." + ute.Field
	}
	return err
}

func unmarshalTypeError(src sem.Value, t reflect.Type) error {
	return &json.UnmarshalTypeError{
		Value:  semKindString(src.Kind),
		Type:   t,
		Offset: offsetForSpan(src.Span),
	}
}

func unmarshalTypeErrorForKind(kind string, t reflect.Type) error {
	return &json.UnmarshalTypeError{
		Value: kind,
		Type:  t,
	}
}

func semKindString(k sem.Kind) string {
	switch k {
	case sem.KindObject:
		return "object"
	case sem.KindArray:
		return "array"
	case sem.KindString:
		return "string"
	case sem.KindNumber:
		return "number"
	case sem.KindBool:
		return "bool"
	case sem.KindNull:
		return "null"
	default:
		return "invalid"
	}
}

func offsetForSpan(sp span.Span) int64 {
	if sp.Start < 0 {
		return 1
	}
	return sp.Start + 1
}
