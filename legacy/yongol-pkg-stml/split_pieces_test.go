//ff:func feature=stml type=test control=iteration dimension=1
//ff:what splitPieces — 구분자로 나눈 조각을 다듬어 값 안 위치와 함께 주고 빈 조각도 남긴다("" 이면 공백으로 나눈다)
package stml

import (
	"fmt"
	"testing"
)

func TestSplitPieces(t *testing.T) {
	cases := []struct {
		value string
		sep   string
		want  string
	}{
		{"a  b", "", "[{a 0} {b 3}]"},
		{"a, , b", ",", "[{a 0} { 3} {b 5}]"},
		{"x", ",", "[{x 0}]"},
		{"", ",", "[{ 0}]"},
		{" a ->b ;\n c", ";", "[{a ->b 1} {c 10}]"},
		{"a::b", "::", "[{a 0} {b 3}]"},
	}
	for _, c := range cases {
		if got := fmt.Sprint(splitPieces(c.value, c.sep)); got != c.want {
			t.Errorf("splitPieces(%q, %q) = %s, want %s", c.value, c.sep, got, c.want)
		}
	}
}
