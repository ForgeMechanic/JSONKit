package jsonkit

import "reflect"

func bindWithStaging(out any, bind func(stage any) error) error {
	rv := reflect.ValueOf(out).Elem()
	stage := reflect.New(rv.Type())
	stageVal := stage.Elem()
	if !rv.IsZero() {
		stageVal.Set(cloneDecodeValue(rv, make(map[visitKey]reflect.Value)))
	}
	if err := bind(stage.Interface()); err != nil {
		return err
	}
	rv.Set(stageVal)
	return nil
}

type visitKey struct {
	typ reflect.Type
	ptr uintptr
}

func cloneDecodeValue(v reflect.Value, seen map[visitKey]reflect.Value) reflect.Value {
	if !v.IsValid() {
		return v
	}

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		key := visitKey{typ: v.Type(), ptr: v.Pointer()}
		if cached, ok := seen[key]; ok {
			return cached
		}
		out := reflect.New(v.Type().Elem())
		seen[key] = out
		out.Elem().Set(cloneDecodeValue(v.Elem(), seen))
		return out
	case reflect.Interface:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		out := reflect.New(v.Type()).Elem()
		out.Set(cloneDecodeValue(v.Elem(), seen))
		return out
	case reflect.Map:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		key := visitKey{typ: v.Type(), ptr: v.Pointer()}
		if cached, ok := seen[key]; ok {
			return cached
		}
		out := reflect.MakeMapWithSize(v.Type(), v.Len())
		seen[key] = out
		iter := v.MapRange()
		for iter.Next() {
			k := cloneDecodeValue(iter.Key(), seen)
			val := cloneDecodeValue(iter.Value(), seen)
			out.SetMapIndex(k, val)
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		key := visitKey{typ: v.Type(), ptr: v.Pointer()}
		if cached, ok := seen[key]; ok {
			return cached
		}
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		seen[key] = out
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(cloneDecodeValue(v.Index(i), seen))
		}
		return out
	case reflect.Array:
		out := reflect.New(v.Type()).Elem()
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(cloneDecodeValue(v.Index(i), seen))
		}
		return out
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		for i := 0; i < v.NumField(); i++ {
			if !out.Field(i).CanSet() {
				continue
			}
			out.Field(i).Set(cloneDecodeValue(v.Field(i), seen))
		}
		return out
	default:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		return out
	}
}
