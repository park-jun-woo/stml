//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleSitemapDuplicate — 사이트맵에 같은 페이지가 두 번 나오면 진단한다(STV-039)
package stml

import "fmt"

// ruleSitemapDuplicate reports a page listed twice in the sitemap.
func ruleSitemapDuplicate(f *facts) []finding {
	seen := map[string]bool{}
	var out []finding
	for _, it := range sitemapItems(f.Site) {
		if it.Page == "" {
			continue
		}
		if seen[it.Page] {
			out = append(out, finding{it.PagePos, fmt.Sprintf("page %s is listed twice in sitemap.html", it.Page), "List each page once; its place decides its layout and access"})
		}
		seen[it.Page] = true
	}
	return out
}
