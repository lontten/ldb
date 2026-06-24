package utils

import "reflect"

// ToSliceValue 将 reflect.Value 表示的切片转为 []reflect.Value，元素顺序与源切片一致。
// v 须为 slice 类型，否则 Len/Index 会 panic。
func ToSliceValue(v reflect.Value) []reflect.Value {
	l := v.Len()
	arr := make([]reflect.Value, l)
	for i := 0; i < l; i++ {
		arr[i] = v.Index(i)
	}
	return arr
}

// ToSlice 将 reflect.Value 表示的切片转为 []any，元素顺序与源切片一致。
// v 须为 slice 类型，否则 Len/Index 会 panic。
func ToSlice(v reflect.Value) []any {
	l := v.Len()
	arr := make([]any, l)
	for i := 0; i < l; i++ {
		arr[i] = v.Index(i).Interface()
	}
	return arr
}

// Contains 判断 list 中是否包含字符串 s。
func Contains(list []string, s string) bool {
	for _, a := range list {
		if a == s {
			return true
		}
	}
	return false
}

// Find 在 list 中查找 s，找到返回下标，否则返回 -1。
func Find(list []string, s string) int {
	for i, a := range list {
		if a == s {
			return i
		}
	}
	return -1
}

// Diff 计算 list1 与 list2 的差集（list1 - list2），结果去重；遍历 map 导致输出顺序不固定。
func Diff[T comparable](list1, list2 []T) []T {
	set1 := make(map[T]struct{}, len(list1))
	for _, e := range list1 {
		set1[e] = struct{}{}
	}
	for _, e := range list2 {
		delete(set1, e)
	}
	result := make([]T, 0, len(set1))
	for e := range set1 {
		result = append(result, e)
	}
	return result
}

// Intersection 计算 list1 与 list2 的交集，结果去重；顺序按 list2 中首次出现的顺序。
func Intersection[T comparable](list1, list2 []T) []T {
	set1 := make(map[T]struct{}, len(list1))
	for _, e := range list1 {
		set1[e] = struct{}{}
	}
	result := make([]T, 0)
	seen := make(map[T]struct{})
	for _, e := range list2 {
		if _, ok := set1[e]; !ok {
			continue
		}
		if _, dup := seen[e]; dup {
			continue
		}
		seen[e] = struct{}{}
		result = append(result, e)
	}
	return result
}

// HasDuplicate 检测 list 中是否存在重复字符串。
// 有重复时返回 (true, 首个重复的字符串)，否则返回 (false, "")。
func HasDuplicate(list []string) (bool, string) {
	seen := make(map[string]struct{}, len(list))
	for _, s := range list {
		if _, exists := seen[s]; exists {
			return true, s
		}
		seen[s] = struct{}{}
	}
	return false, ""
}
