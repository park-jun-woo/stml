//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml21Confirm — 확인 선언의 모양(confirmShape)과 한 action의 두 번째 확인을 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml21Confirm(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"one confirmation each", map[string]string{"a.html": "<main>\n  <button data-action=\"A\" data-confirm=\"Sure?\">x</button>\n  <form data-action=\"B\"><dialog data-confirm>really?</dialog><p>x</p></form>\n</main>\n"}, nil},
		{"bad shape, second confirmation", map[string]string{"a.html": "<main>\n  <form data-action=\"B\" data-confirm=\"Sure?\">\n    <dialog data-confirm>really?</dialog>\n  </form>\n  <button data-action=\"C\" data-confirm=\"type-match\">x</button>\n</main>\n"}, []string{
			"a.html:5:27 data-confirm on an action holds the confirmation message",
			"a.html:3:13 a second confirmation for action \"B\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml21Confirm(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
