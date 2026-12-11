//ff:func feature=stml type=test control=iteration dimension=1
//ff:what utilityProblem — Tailwind 유틸리티 낱말이나 유틸리티 이름공간("<접두>-…")이면 까닭, 아니면 ""
package stml

import "testing"

func TestUtilityProblem(t *testing.T) {
	cases := []struct {
		tok, want string
	}{
		{"antialiased", "a Tailwind utility"},
		{"flex", "a Tailwind utility"},
		{"p-4", "in the Tailwind utility namespace p-*"},
		{"bg-background", "in the Tailwind utility namespace bg-*"},
		{"h-full", "in the Tailwind utility namespace h-*"},
		{"grid-cols-2", "in the Tailwind utility namespace grid-*"},
		{"card", ""},
		{"btn-primary", ""},
		{"pad-x", ""},
	}
	for _, c := range cases {
		if got := utilityProblem(c.tok); got != c.want {
			t.Errorf("utilityProblem(%q) = %q, want %q", c.tok, got, c.want)
		}
	}
}
