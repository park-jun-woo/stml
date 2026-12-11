//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isRoutePattern — "/" 또는 소문자 낱말·:Name·:Name? 마디로 된 경로 꼴만 참
package stml

import "testing"

func TestIsRoutePattern(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"/", true},
		{"/units", true},
		{"/units/:UnitID", true},
		{"/a/:Id?/b.c_d-e", true},
		{"", false},
		{"units", false},
		{"/Units", false},
		{"/a/", false},
		{"//", false},
		{"/:1x", false},
		{"/a?", false},
	}
	for _, c := range cases {
		if got := isRoutePattern(c.in); got != c.want {
			t.Errorf("isRoutePattern(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
