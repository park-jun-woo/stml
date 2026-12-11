//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what ParseSitemap — sitemap.html 바이트를 Sitemap과 parse 진단으로 읽는다(최상위는 <nav data-sitemap>만)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// ParseSitemap reads frontend/sitemap.html. Every top-level element must be
// a <nav data-sitemap> block; anything else, or no block at all, is a
// STP-009 diagnostic.
func ParseSitemap(file string, src []byte) (*Sitemap, []diagnostic.Diagnostic) {
	top, diags := parseTree(file, src)
	d := &decorator{kind: kindSitemap}
	sm := &Sitemap{File: file}
	for _, c := range top {
		if nav := d.sitemapNav(c); nav != nil {
			sm.Navs = append(sm.Navs, nav)
		}
	}
	if len(sm.Navs) == 0 {
		d.report(diagnostic.Pos{File: file}, CodeStructure, "the sitemap declares no <nav data-sitemap> block", "Declare at least one <nav data-sitemap> with a <ul>/<li data-page> tree, or remove the file")
	}
	diags = append(diags, d.diags...)
	diagnostic.Sort(diags)
	return sm, diags
}
