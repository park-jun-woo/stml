//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml01RootAttrs — 페이지 수준 속성이 뿌리에만 있으면 조용하고, 뿌리 아래 요소에 있으면 속성마다 그 위치에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml01RootAttrs(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"root only, and a layout", map[string]string{"a.html": "<main data-route=\"/a\" data-layout=\"app\" data-access=\"auth\" data-roles=\"admin\" data-feature=\"f1\" data-contract=\"APage\">\n  <p>x</p>\n</main>\n", "layouts/app.html": "<main>\n  <slot data-outlet></slot>\n</main>\n"}, nil},
		{"below the root", map[string]string{"a.html": "<main>\n  <section data-layout=\"app\" data-roles=\"admin\">\n  </section>\n  <p data-route=\"/b\" data-access=\"guest\" data-feature=\"f1\" data-contract=\"Comp\">x</p>\n</main>\n"}, []string{
			"a.html:2:12 data-layout is a page-level attribute but sits below the page root",
			"a.html:2:30 data-roles is a page-level attribute but sits below the page root",
			"a.html:4:6 data-route is a page-level attribute but sits below the page root",
			"a.html:4:22 data-access is a page-level attribute but sits below the page root",
			"a.html:4:42 data-feature is a page-level attribute but sits below the page root",
			"a.html:4:60 data-contract is a page-level attribute but sits below the page root",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml01RootAttrs(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
