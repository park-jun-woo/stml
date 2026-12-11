//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml16DuplicateErrorCase — 한 action 안에서 겹친 상태·코드와 두 번째 나머지 담당을 진단하고, 다른 action의 같은 상태는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml16DuplicateErrorCase(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"distinct", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <p data-on-error=\"409 409:dup\">a</p>\n    <p data-on-error>c</p>\n  </form>\n  <form data-action=\"B\"><p data-on-error=\"409\">e</p><p data-on-error>d</p></form>\n</main>\n"}, nil},
		{"repeated", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <p data-on-error=\"409 409:dup\">a</p>\n    <p data-on-error=\"409 404\">b</p>\n    <p data-on-error>c</p>\n    <p data-on-error>d</p>\n  </form>\n</main>\n"}, []string{
			"a.html:4:23 the error case 409 is declared twice in this action",
			"a.html:6:8 the error case catch-all (valueless data-on-error) is declared twice in this action",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml16DuplicateErrorCase(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
