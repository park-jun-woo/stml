//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isIdent — 필드·prop 이름 하나(점 없음)만 참
package stml

import "testing"

func TestIsIdent(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"name", true},
		{"_id", true},
		{"A1", true},
		{"", false},
		{"a.b", false},
		{"a-b", false},
		{"1a", false},
	}
	for _, c := range cases {
		if got := isIdent(c.in); got != c.want {
			t.Errorf("isIdent(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
