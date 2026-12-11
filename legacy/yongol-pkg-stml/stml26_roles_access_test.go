//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml26RolesAccess — 페이지 뿌리·사이트맵 항목의 data-roles와 auth 아닌 data-access를 access 값 위치에 진단하고, 뿌리 없는 페이지도 견딘다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml26RolesAccess(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"auth or no roles", map[string]string{"a.html": "<main data-access=\"auth\" data-roles=\"admin\"></main>\n", "b.html": "<main data-roles=\"admin\"></main>\n", "c.html": "<main data-access=\"guest\"></main>\n", "sitemap.html": "<nav data-sitemap>\n  <ul>\n    <li data-page=\"a\" data-access=\"auth\" data-roles=\"admin\">A</li>\n    <li data-page=\"b\" data-roles=\"admin\">B</li>\n    <li data-page=\"c\" data-access=\"guest\">C</li>\n  </ul>\n</nav>\n"}, nil},
		{"guest page, public entry", map[string]string{"a.html": "<main data-access=\"guest\" data-roles=\"admin\"></main>\n", "sitemap.html": "<nav data-sitemap>\n  <ul>\n    <li data-page=\"a\" data-access=\"public\" data-roles=\"admin\">A</li>\n  </ul>\n</nav>\n"}, []string{
			"a.html:1:20 data-roles with data-access \"guest\"",
			"sitemap.html:3:36 data-roles with data-access \"public\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml26RolesAccess(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
	if got := stml26RolesAccess(&Site{Pages: []*Page{{Name: "empty"}}}); len(got) != 0 {
		t.Errorf("page without root: got %v", got)
	}
}
