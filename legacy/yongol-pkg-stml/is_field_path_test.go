//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isFieldPath — 점으로 이은 식별자 경로만 참
package stml

import "testing"

func TestIsFieldPath(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"name", true},
		{"owner.name", true},
		{"a_1.b2._c", true},
		{"", false},
		{"a.", false},
		{".a", false},
		{"a..b", false},
		{"a-b", false},
		{"1a", false},
	}
	for _, c := range cases {
		if got := isFieldPath(c.in); got != c.want {
			t.Errorf("isFieldPath(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
