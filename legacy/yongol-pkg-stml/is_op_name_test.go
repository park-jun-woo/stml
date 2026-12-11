//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isOpName — PascalCase 이름(operationId·컴포넌트)만 참
package stml

import "testing"

func TestIsOpName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"ListUnits", true},
		{"A", true},
		{"Get2", true},
		{"listUnits", false},
		{"", false},
		{"List_Units", false},
		{"List-Units", false},
	}
	for _, c := range cases {
		if got := isOpName(c.in); got != c.want {
			t.Errorf("isOpName(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
