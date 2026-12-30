package utils

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToSliceValue(t *testing.T) {
	tests := []struct {
		name    string
		in      any
		wantAny []any
	}{
		{name: "empty slice", in: []int{}, wantAny: []any{}},
		{name: "non-empty int slice", in: []int{1, 2, 3}, wantAny: []any{1, 2, 3}},
		{name: "string slice", in: []string{"a", "b"}, wantAny: []any{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			got := ToSliceValue(reflect.ValueOf(tt.in))
			as.Len(got, len(tt.wantAny))
			for i, w := range tt.wantAny {
				as.Equal(w, got[i].Interface())
			}
		})
	}
}

func TestToSlice(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want []any
	}{
		{
			name: "empty slice",
			in:   []int{},
			want: []any{},
		},
		{
			name: "non-empty int slice",
			in:   []int{1, 2, 3},
			want: []any{1, 2, 3},
		},
		{
			name: "string slice",
			in:   []string{"hello", "world"},
			want: []any{"hello", "world"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			got := ToSlice(reflect.ValueOf(tt.in))
			as.Equal(tt.want, got)
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name string
		list []string
		s    string
		want bool
	}{
		{name: "found", list: []string{"a", "b", "c"}, s: "b", want: true},
		{name: "not found", list: []string{"a", "b", "c"}, s: "d", want: false},
		{name: "empty list", list: []string{}, s: "a", want: false},
		{name: "empty string element", list: []string{"", "a"}, s: "", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			as.Equal(tt.want, Contains(tt.list, tt.s))
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		name string
		list []string
		s    string
		want int
	}{
		{name: "found at index 0", list: []string{"a", "b", "c"}, s: "a", want: 0},
		{name: "found at middle", list: []string{"a", "b", "c"}, s: "b", want: 1},
		{name: "not found", list: []string{"a", "b", "c"}, s: "d", want: -1},
		{name: "empty list", list: []string{}, s: "a", want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			as.Equal(tt.want, Find(tt.list, tt.s))
		})
	}
}

func TestDiff(t *testing.T) {
	tests := []struct {
		name   string
		list1  []string
		list2  []string
		want   []string
	}{
		{name: "basic diff", list1: []string{"a", "b", "c"}, list2: []string{"b"}, want: []string{"a", "c"}},
		{name: "both empty", list1: []string{}, list2: []string{}, want: []string{}},
		{name: "list2 empty", list1: []string{"a", "b"}, list2: []string{}, want: []string{"a", "b"}},
		{name: "list1 empty", list1: []string{}, list2: []string{"a"}, want: []string{}},
		{name: "dedup list1", list1: []string{"a", "a", "b"}, list2: []string{"a"}, want: []string{"b"}},
		{name: "full overlap", list1: []string{"a", "b"}, list2: []string{"a", "b"}, want: []string{}},
		{name: "no overlap", list1: []string{"a", "b"}, list2: []string{"c", "d"}, want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			as.ElementsMatch(tt.want, Diff(tt.list1, tt.list2))
		})
	}
}

func TestIntersection(t *testing.T) {
	tests := []struct {
		name  string
		list1 []string
		list2 []string
		want  []string
	}{
		{name: "basic intersection", list1: []string{"a", "b", "c"}, list2: []string{"b", "c", "d"}, want: []string{"b", "c"}},
		{name: "no intersection", list1: []string{"a", "b"}, list2: []string{"c", "d"}, want: []string{}},
		{name: "both empty", list1: []string{}, list2: []string{}, want: []string{}},
		{name: "list1 empty", list1: []string{}, list2: []string{"a"}, want: []string{}},
		{name: "dedup by list2 order", list1: []string{"a", "b", "c"}, list2: []string{"c", "b", "c", "a"}, want: []string{"c", "b", "a"}},
		{name: "list1 duplicates", list1: []string{"a", "a", "b"}, list2: []string{"a", "b"}, want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			as.Equal(tt.want, Intersection(tt.list1, tt.list2))
		})
	}
}

func TestHasDuplicate(t *testing.T) {
	tests := []struct {
		name      string
		list      []string
		wantHas   bool
		wantValue string
	}{
		{name: "no duplicate", list: []string{"a", "b", "c"}, wantHas: false, wantValue: ""},
		{name: "has duplicate", list: []string{"a", "b", "a"}, wantHas: true, wantValue: "a"},
		{name: "first duplicate value", list: []string{"x", "y", "y", "z"}, wantHas: true, wantValue: "y"},
		{name: "empty list", list: []string{}, wantHas: false, wantValue: ""},
		{name: "single element", list: []string{"a"}, wantHas: false, wantValue: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := assert.New(t)
			has, val := HasDuplicate(tt.list)
			as.Equal(tt.wantHas, has)
			as.Equal(tt.wantValue, val)
		})
	}
}
