//ff:func feature=stml type=test control=iteration dimension=1
//ff:what ParseSitemap — 최상위 <nav data-sitemap>만 블록으로 읽고, 다른 것(글자·다른 요소·data-sitemap 없는 nav)과 블록 없음은 STP-009
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseSitemap(t *testing.T) {
	cases := []struct {
		src   string
		navs  string // nav line:col and item count
		diags string
	}{
		{"<nav data-sitemap>\n<ul>\n<li data-page=\"users\"></li>\n</ul>\n</nav>", "1:1/1", ""},
		{"<nav data-sitemap></nav>\r\n<nav data-sitemap data-entry></nav>", "1:1/0 2:1/0", ""},
		{"", "", "STP-009@0:0"},
		{"  \n", "", "STP-009@0:0"},
		{"<nav></nav>", "", "STP-009@0:0;STP-009@1:1"},
		{"x\n<nav></nav>\n<main></main>\n<nav data-sitemap data-entry></nav>\n<p", "4:1/0", "STP-009@1:1;STP-009@2:1;STP-009@3:1;STP-002@5:1"},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("f/sitemap.html", []byte(c.src))
		var navs, diags []string
		for _, n := range sm.Navs {
			navs = append(navs, fmt.Sprintf("%d:%d/%d", n.Pos.Line, n.Pos.Col, len(n.Items)))
		}
		for _, d := range ds {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if n, d := strings.Join(navs, " "), strings.Join(diags, ";"); sm.File != "f/sitemap.html" || n != c.navs || d != c.diags {
			t.Errorf("ParseSitemap(%q) = %q [%s] [%s], want [%s] [%s]", c.src, sm.File, n, d, c.navs, c.diags)
		}
	}
}
