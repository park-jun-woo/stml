//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isNumber — 음수 부호를 허용한 정수만 참(소수 아님)
package stml

import "testing"

func TestIsNumber(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"0", true},
		{"42", true},
		{"-3", true},
		{"", false},
		{"-", false},
		{"2.5", false},
		{"+1", false},
		{"1a", false},
		{"--1", false},
	}
	for _, c := range cases {
		if got := isNumber(c.in); got != c.want {
			t.Errorf("isNumber(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
