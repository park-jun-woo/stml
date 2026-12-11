//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isFeatureID — snake_case 기능 id(소문자로 시작)만 참
package stml

import "testing"

func TestIsFeatureID(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"billing", true},
		{"unit_list2", true},
		{"", false},
		{"Billing", false},
		{"2fa", false},
		{"unit-list", false},
		{"_x", false},
	}
	for _, c := range cases {
		if got := isFeatureID(c.in); got != c.want {
			t.Errorf("isFeatureID(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
