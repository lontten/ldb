//  Copyright 2025 lontten lontten@163.com
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.

package ldb

import (
	"reflect"
)

// atom 原子类型			#作为字段使用。
// composite 非原子类型		#多个atom组成的实体类

// ------------------base------------------
// 是否基本类型
func _isBaseType(t reflect.Type) bool {
	kind := t.Kind()
	if reflect.Invalid < kind && kind < reflect.Array {
		return true
	}
	if reflect.String == kind {
		return true
	}
	return false
}

// ------------------struct------------------
// 是否struct类型
func _isStructType(t reflect.Type) bool {
	return t.Kind() == reflect.Struct
}

// is 是否 slice has 是否有内容
func baseMapType(t reflect.Type) (is, has bool) {
	if t.Kind() != reflect.Map {
		return false, false
	}
	if t.Len() == 0 {
		return true, false
	}

	return true, true
}

func _isScannerType(t reflect.Type) bool {
	if t.Implements(ImpScanner) {
		return true
	}
	if reflect.PointerTo(t).Implements(ImpScanner) {
		return true
	}
	return false
}

func isScannerType(t reflect.Type) bool {
	if _isBaseType(t) {
		return true
	}
	return _isScannerType(t)
}

func isValuerType(t reflect.Type) bool {
	if _isBaseType(t) {
		return true
	}
	return t.Implements(ImpValuer)
}

// -------------ptr-----------------
// 是指针类型，返回指针的基类型,如果是ptr，但是是nil，则返回error
func basePtrType(t reflect.Type) (bool, reflect.Type) {
	if t.Kind() == reflect.Pointer {
		return true, t.Elem()
	}
	return false, t
}

// v not valid 返回 err
// v 不是 ptr，返回false
// v 是 ptr，如果v是nil，则返回error，v 否则返回 v的指向
func basePtrValue(v reflect.Value) (bool, reflect.Value, error) {
	if !v.IsValid() {
		return false, v, ErrNil
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return false, v, ErrNil
		}
		return true, v.Elem(), nil
	}
	return false, v, nil
}

// -----------------slice---------------
// 是数组类型，返回数组的基础类型
func baseSliceType(t reflect.Type) (bool, reflect.Type) {
	if isValuerType(t) {
		return false, t
	}

	if t.Kind() == reflect.Slice {
		return true, t.Elem()
	}
	return false, t
}

// --------------------
// 数据原子性
// atom composite
// 检查是 atom 还是 composite
// base和实现valuer的是 atom 即可以作为实体类 字段的数据类型，可以对应一个数据库字段
// 否则，并且类型是struct、map的是composite 即拥有多个 字段属性的 实体类，对应一条查询记录
// 其他为 invalid
type atomType int

const (
	Invalid atomType = iota
	Atom
	Composite
)

func checkAtomType(t reflect.Type) atomType {
	is := isValuerType(t)
	if is {
		return Atom
	}

	is = _isStructType(t)
	if is {
		return Composite
	}

	is, _ = baseMapType(t)
	if is {
		return Composite
	}
	return Invalid
}

// 检查map key是否string，value是否valuer/scanner
func checkMapFieldValue(v reflect.Value) bool {
	key := v.MapKeys()[0]
	if key.Kind() != reflect.String {
		return false
	}

	t := v.MapIndex(key).Type()
	return isFieldVS(t)
}

// -----------------------struct--------------------------------
// 检查 struct field，value是否valuer/scanner
func checkStructFieldVS(t reflect.Type) error {
	numField := t.NumField()
	for i := 0; i < numField; i++ {
		err := checkFieldVS(t.Field(i).Type)
		if err != nil {
			return err
		}
	}
	return nil
}
