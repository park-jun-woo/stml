//ff:func feature=stml type=test control=iteration dimension=1
//ff:what targetProblem — 맞는 페이지 경로 없는 고정 경로, 없는 페이지 이름의 이유; 풀리면 ""
package stml

import "testing"

func TestTargetProblem(t *testing.T) {
	site := &Site{Pages: []*Page{{Name: "home"}}}
	rows := []struct{ target, want string }{
		{"/", ""},
		{"/home", ""},
		{"/ghost", "path /ghost matches no page route"},
		{"home", ""},
		{"ghost", `"ghost" is not a page`},
	}
	for _, r := range rows {
		if got := targetProblem(site, r.target); got != r.want {
			t.Errorf("targetProblem(%q) = %q, want %q", r.target, got, r.want)
		}
	}
}
