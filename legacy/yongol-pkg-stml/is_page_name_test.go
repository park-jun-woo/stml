//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isPageName — 페이지·레이아웃 이름(.html 없는 소문자 파일 이름)만 참
package stml

import "testing"

func TestIsPageName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"index", true},
		{"unit-detail", true},
		{"2fa_setup", true},
		{"", false},
		{"Index", false},
		{"_x", false},
		{"a.html", false},
		{"a/b", false},
	}
	for _, c := range cases {
		if got := isPageName(c.in); got != c.want {
			t.Errorf("isPageName(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
