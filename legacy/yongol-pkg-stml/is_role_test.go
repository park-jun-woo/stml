//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isRole — 역할 이름 꼴(글자·_로 시작, 글자·수·_ . -)만 참
package stml

import "testing"

func TestIsRole(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"admin", true},
		{"org.owner", true},
		{"Super-User_2", true},
		{"", false},
		{"1admin", false},
		{"a b", false},
		{"a:b", false},
	}
	for _, c := range cases {
		if got := isRole(c.in); got != c.want {
			t.Errorf("isRole(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
