//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isQueryName — URL 쿼리 이름 꼴(글자·_로 시작, 글자·수·_ . -)만 참
package stml

import "testing"

func TestIsQueryName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"q", true},
		{"page.size", true},
		{"sort-by", true},
		{"_x", true},
		{"", false},
		{"1a", false},
		{"a b", false},
		{"a&b", false},
	}
	for _, c := range cases {
		if got := isQueryName(c.in); got != c.want {
			t.Errorf("isQueryName(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
