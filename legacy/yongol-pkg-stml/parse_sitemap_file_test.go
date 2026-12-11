//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseSitemapFile — 파일을 읽어 ParseSitemap하고 진단을 뒤에 잇는다; 못 읽으면 파일만 든 Sitemap과 STP-001
package stml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestParseSitemapFile(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"ok/sitemap.html":    "<nav data-sitemap>\n<ul>\n<li data-page=\"users\"></li>\n</ul>\n</nav>",
		"empty/sitemap.html": "",
	})
	if err := os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "sitemap.html")); err != nil {
		t.Fatal(err)
	}
	prior := diagnostic.Diagnostic{Code: "PRIOR"}
	cases := []struct {
		file  string
		navs  int
		diags string
	}{
		{"ok/sitemap.html", 1, "PRIOR"},
		{"empty/sitemap.html", 0, "PRIOR;STP-009@0:0"},
		{"sitemap.html", 0, "PRIOR;STP-001@0:0"},
		{"missing/sitemap.html", 0, "PRIOR;STP-001@0:0"},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.file)
		sm, ds := parseSitemapFile(path, []diagnostic.Diagnostic{prior})
		diags := []string{ds[0].Code}
		for _, d := range ds[1:] {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col)+map[bool]string{true: "", false: "(file " + d.File + ")"}[d.File == path])
		}
		if d := strings.Join(diags, ";"); sm.File != path || len(sm.Navs) != c.navs || d != c.diags {
			t.Errorf("parseSitemapFile(%s) = %q %d navs [%s], want %d navs [%s]", c.file, sm.File, len(sm.Navs), d, c.navs, c.diags)
		}
	}
}
