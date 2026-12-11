//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what ParseDir — 프런트엔드 폴더 하나(페이지, layouts/, sitemap.html, components/)를 Site로 읽는다
package stml

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// ParseDir reads one frontend directory: frontend/ of a single-site
// project, or frontend/<domain>/ of one domain. Pages are <dir>/*.html
// except sitemap.html; layouts are <dir>/layouts/*.html; components are
// the <dir>/components/*.tsx names. An .html file anywhere else is not
// read and is reported (STP-010). Diagnostics are sorted.
func ParseDir(dir string) (*Site, []diagnostic.Diagnostic) {
	site := &Site{Dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return site, []diagnostic.Diagnostic{readDiag(dir, err)}
	}
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		switch {
		case e.IsDir() && e.Name() == LayoutsDir:
			site.Layouts, diags = parseLayouts(path, diags)
		case e.IsDir() && e.Name() == ComponentsDir:
			site.Components, diags = componentNames(path, diags)
		case e.IsDir():
			diags = append(diags, strayHTML(path)...)
		case e.Name() == SitemapFile:
			site.Sitemap, diags = parseSitemapFile(path, diags)
		case strings.HasSuffix(e.Name(), ".html"):
			var page *Page
			page, diags = parsePageFile(path, diags)
			site.Pages = append(site.Pages, page)
		}
	}
	diagnostic.Sort(diags)
	return site, diags
}
