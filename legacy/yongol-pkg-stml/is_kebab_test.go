//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isKebab — kebab-case 이름(소문자로 시작, - 로 이은 소문자·수)만 참
package stml

import "testing"

func TestIsKebab(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"icon", true},
		{"arrow-left", true},
		{"h2-x", true},
		{"", false},
		{"Arrow", false},
		{"a--b", false},
		{"a-", false},
		{"-a", false},
		{"a_b", false},
		{"2x", false},
	}
	for _, c := range cases {
		if got := isKebab(c.in); got != c.want {
			t.Errorf("isKebab(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
