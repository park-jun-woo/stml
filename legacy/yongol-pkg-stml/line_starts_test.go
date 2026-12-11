//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lineStarts — 줄마다 시작 바이트(첫 줄 0, \n 다음 칸; CRLF는 \n 기준, 다중 바이트는 바이트로 셈)
package stml

import (
	"fmt"
	"testing"
)

func TestLineStarts(t *testing.T) {
	cases := []struct {
		src  string
		want []int
	}{
		{"", []int{0}},
		{"abc", []int{0}},
		{"a\nb", []int{0, 2}},
		{"a\n", []int{0, 2}},
		{"\n\n", []int{0, 1, 2}},
		{"a\r\nb\r\n", []int{0, 3, 6}},
		{"한글\n<p>", []int{0, 7}},
		{"a\rb", []int{0}},
	}
	for _, c := range cases {
		if got := lineStarts([]byte(c.src)); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("lineStarts(%q) = %v, want %v", c.src, got, c.want)
		}
	}
}
