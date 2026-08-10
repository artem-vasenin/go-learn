package main

import (
	"testing"
)

type testData struct {
	list []string
	want string
}

func TestJoin(t *testing.T) {
	data := []testData{
		{[]string{}, ""},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a and b"},
		{[]string{"a", "b", "c"}, "a, b and c"},
		{[]string{"a", "b", "c", "d"}, "a, b, c and d"},
	}
	for _, d := range data {
		got := JoinPrh(d.list)
		if got != d.want {
			t.Errorf("JoinPrh (%#v) = %#v, want %#v", d.list, got, d.want)
		}
	}
}
