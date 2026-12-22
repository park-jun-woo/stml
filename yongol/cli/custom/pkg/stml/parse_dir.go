//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what ParseDir — 프런트 폴더 하나(페이지, 레이아웃, 사이트맵, 컴포넌트 계약)를 읽어 Site와 parse 진단을 돌려준다
package stml

import (
	"cmp"
	"os"
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// ParseDir reads one frontend directory (<specs>/frontend/ for one site,
// <specs>/frontend/<domain>/ for one domain): its pages (*.html), layouts
// (layouts/*.html), sitemap.html and component contracts
// (components/<name>.yaml, with components/<name>.tsx). Parts that fail to
// parse are reported and read as far as they go. Run Check on the result
// only when the parse diagnostics are generable (diagnostic.Generable).
func ParseDir(dir string) (*Site, []diagnostic.Diagnostic) {
	site := &Site{Dir: dir, Components: map[string]*Contract{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return site, []diagnostic.Diagnostic{readDiag(dir, err)}
	}
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		diags = append(diags, readEntry(site, dir, e)...)
	}
	resolveSite(site)
	slices.SortFunc(site.Pages, func(a, b *Page) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(site.Layouts, func(a, b *Layout) int { return cmp.Compare(a.Name, b.Name) })
	diagnostic.Sort(diags)
	return site, diags
}
