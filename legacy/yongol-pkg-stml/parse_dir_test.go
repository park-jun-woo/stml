//ff:func feature=stml type=test control=iteration dimension=1
//ff:what ParseDir — 페이지(sitemap.html 빼고)·layouts/·sitemap.html·components/*.tsx를 읽고, 다른 폴더의 .html은 STP-010, 못 읽으면 STP-001; 진단은 파일·위치 순
package stml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDir(t *testing.T) {
	full := writeSite(t, map[string]string{
		"users.html":           "<main data-route=\"/users\">\n  <h1>사용자</h1>\n</main>",
		"b.html":               "<main>\r\n<p>\r\n</main>",
		"sitemap.html":         "<nav data-sitemap>\n<ul>\n<li data-page=\"users\"></li>\n</ul>\n</nav>",
		"layouts/main.html":    "<main>\n<slot data-outlet></slot>\n</main>",
		"layouts/old/x.html":   "",
		"components/Chart.tsx": "",
		"components/x.html":    "",
		"drafts/deep/z.html":   "",
		"notes.txt":            "",
	})
	if err := os.Symlink(filepath.Join(full, "nowhere"), filepath.Join(full, "broken.html")); err != nil {
		t.Fatal(err)
	}
	bare := writeSite(t, map[string]string{"home.html": "<main></main>", "README.md": ""})
	badMap := writeSite(t, map[string]string{"home.html": "<main></main>", "sitemap.html": "<main></main>"})
	cases := []struct{ dir, want, diags string }{
		{full, "pages=b broken users layouts=main sitemap=1 components=Chart", "STP-002 b.html@2:1;STP-001 broken.html@0:0;STP-010 components/x.html@0:0;STP-010 drafts/deep/z.html@0:0;STP-010 layouts/old/x.html@0:0"},
		{bare, "pages=home layouts= sitemap=-1 components=", ""},
		{badMap, "pages=home layouts= sitemap=0 components=", "STP-009 sitemap.html@0:0;STP-009 sitemap.html@1:1"},
		{filepath.Join(full, "missing"), "pages= layouts= sitemap=-1 components=", "STP-001 missing@0:0"},
	}
	for _, c := range cases {
		site, ds := ParseDir(c.dir)
		var pages, layouts, diags []string
		for _, p := range site.Pages {
			pages = append(pages, p.Name)
		}
		for _, l := range site.Layouts {
			layouts = append(layouts, l.Name)
		}
		for _, d := range ds {
			diags = append(diags, fmt.Sprintf("%s %s@%d:%d", d.Code, strings.TrimPrefix(strings.TrimPrefix(d.File, c.dir+"/"), full+"/"), d.Line, d.Col))
		}
		navs := -1
		if site.Sitemap != nil {
			navs = len(site.Sitemap.Navs)
		}
		got := fmt.Sprintf("pages=%s layouts=%s sitemap=%d components=%s", strings.Join(pages, " "), strings.Join(layouts, " "), navs, strings.Join(site.Components, " "))
		if d := strings.Join(diags, ";"); site.Dir != c.dir || got != c.want || d != c.diags {
			t.Errorf("ParseDir(%s) = %s [%s], want %s [%s]", c.dir, got, d, c.want, c.diags)
		}
	}
}
