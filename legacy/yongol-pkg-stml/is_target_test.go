//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isTarget — "/"로 시작하는 정적 경로나 페이지 이름이면 참
package stml

import "testing"

func TestIsTarget(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"/", true},
		{"/units?x=1", true},
		{"unit-detail", true},
		{"", false},
		{"/a b", false},
		{"Unit", false},
		{"http://x", false},
	}
	for _, c := range cases {
		if got := isTarget(c.in); got != c.want {
			t.Errorf("isTarget(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
