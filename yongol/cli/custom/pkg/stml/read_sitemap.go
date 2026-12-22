//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what readSitemap — sitemap.html을 읽는다(맨 위는 <nav data-sitemap> 블록만)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// readSitemap reads sitemap.html: <nav data-sitemap> blocks at the top
// level, each holding <ul> lists of <li> items.
func readSitemap(path string, src []byte) (*Sitemap, []diagnostic.Diagnostic) {
	kids, diags := parseTree(path, src)
	r := &sitemapReader{file: path, diags: diags}
	sm := &Sitemap{File: path}
	for _, k := range kids {
		if b := r.block(k); b != nil {
			sm.Blocks = append(sm.Blocks, b)
		}
	}
	if len(kids) == 0 {
		r.report(diagnostic.Pos{File: path, Line: 1, Col: 1}, CodeStructure, "sitemap.html has no <nav data-sitemap> block", "Write the site tree, or remove sitemap.html")
	}
	return sm, r.diags
}
