package utils

import "reflect"

func ToSliceValue(v reflect.Value) []reflect.Value {
	l := v.Len()
	arr := make([]reflect.Value, l)
	for i := 0; i < l; i++ {
		arr[i] = v.Index(i)
	}
	return arr
}

func ToSlice(v reflect.Value) []any {
	l := v.Len()
	arr := make([]any, l)
	for i := 0; i < l; i++ {
		arr[i] = v.Index(i).Interface()
	}
	return arr
}

func Contains(list []string, s string) bool {
	for _, a := range list {
		if a == s {
			return true
		}
	}
	return false
}

func Find(list []string, s string) int {
	for i, a := range list {
		if a == s {
			return i
		}
	}
	return -1
}

// Diff 计算 list1 与 list2 的差集（list1 - list2），有去重逻辑。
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

// Intersection 计算 list1 与 list2 的交集，有去重逻辑；结果按 list2 中首次出现的顺序排列。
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

// HasDuplicate 检测字符串切片中是否存在重复元素
// 返回：bool - 有重复返回true，无重复返回false
func HasDuplicate(list []string) (bool, string) {
	// 定义map记录已出现的字符串，key为字符串，value用空结构体节省内存
	seen := make(map[string]struct{}, len(list))
	// 遍历切片中的每个字符串
	for _, s := range list {
		// 检查当前字符串是否已在map中
		if _, exists := seen[s]; exists {
			return true, s // 存在重复，直接返回true
		}
		seen[s] = struct{}{}
	}
	// 遍历完成无重复，返回false
	return false, ""
}
