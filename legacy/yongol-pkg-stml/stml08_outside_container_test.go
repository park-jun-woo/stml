//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml08OutsideContainer — <search data-for> 밖 data-param과 <dialog data-confirm> 밖 data-confirm-input을 진단하고, 안에 있는 것은 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml08OutsideContainer(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"inside", map[string]string{"a.html": "<main>\n  <search data-for=\"L\"><input data-param=\"q\"></search>\n  <form data-action=\"A\"><dialog data-confirm=\"type-match\" data-match=\"name\"><input data-confirm-input></dialog></form>\n</main>\n"}, nil},
		{"outside", map[string]string{"a.html": "<main>\n  <input data-param=\"q\">\n  <form data-action=\"A\">\n    <input data-confirm-input>\n    <dialog><input data-confirm-input></dialog>\n  </form>\n</main>\n"}, []string{
			"a.html:2:22 data-param sits outside a <search data-for>",
			"a.html:4:5 data-confirm-input sits outside a <dialog data-confirm>",
			"a.html:5:13 data-confirm-input sits outside a <dialog data-confirm>",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml08OutsideContainer(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
