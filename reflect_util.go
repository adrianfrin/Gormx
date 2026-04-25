package gormx

import "reflect"

// Indirect 解引用非空指针值。
func Indirect(reflectValue reflect.Value) reflect.Value {
	for reflectValue.IsValid() && reflectValue.Kind() == reflect.Ptr && !reflectValue.IsNil() {
		reflectValue = reflectValue.Elem()
	}
	return reflectValue
}

// IndirectType 解引用指针和切片类型。
func IndirectType(reflectType reflect.Type) reflect.Type {
	if reflectType == nil {
		return nil
	}
	for reflectType.Kind() == reflect.Ptr || reflectType.Kind() == reflect.Slice {
		reflectType = reflectType.Elem()
	}
	return reflectType
}

func modelType[T any]() reflect.Type {
	var m T
	return IndirectType(reflect.TypeOf(m))
}

// Interface2Array 将 interface{} 转换为 []interface{}
// s 可以是一个数组或者单个元素
func Interface2Array(s any) []any {
	v := Indirect(reflect.ValueOf(s))
	if !v.IsValid() {
		return nil
	}

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []any{v.Interface()}
	}

	arr := make([]any, 0, v.Len())
	for i := range v.Len() {
		arr = append(arr, v.Index(i).Interface())
	}

	return arr
}
