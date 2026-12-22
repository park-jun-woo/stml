//ff:func feature=stml type=test control=iteration dimension=1
//ff:what classProblem — class 토큰이 컴포넌트 클래스 이름이 아닌 까닭(임의 값, 변형 접두, 형식, 유틸리티), 이름이면 ""
package stml

import "testing"

func TestClassProblem(t *testing.T) {
	cases := []struct {
		tok, want string
	}{
		{"btn-primary", ""},
		{"card", ""},
		{"p-[13px]", "an arbitrary value"},
		{"[mask:x]", "an arbitrary value"},
		{"hover:card", "a variant prefix (hover:, md:, dark:, …)"},
		{"Text", "not a component class name (lower-case words joined by -)"},
		{"card_x", "not a component class name (lower-case words joined by -)"},
		{"antialiased", "a Tailwind utility"},
		{"p-4", "in the Tailwind utility namespace p-*"},
		{"bg-background", "in the Tailwind utility namespace bg-*"},
	}
	for _, c := range cases {
		if got := classProblem(c.tok); got != c.want {
			t.Errorf("classProblem(%q) = %q, want %q", c.tok, got, c.want)
		}
	}
}
