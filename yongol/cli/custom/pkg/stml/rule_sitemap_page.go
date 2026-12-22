//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleSitemapPage — 사이트맵 data-page가 없는 페이지를 가리키면 진단한다(STV-037)
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// ruleSitemapPage reports sitemap items naming no page.
func ruleSitemapPage(f *facts) []finding {
	var out []finding
	for _, it := range sitemapItems(f.Site) {
		if judge(policy.CheckingSTV037, map[string]any{"name": it.Page, "items": f.Pages}) {
			out = append(out, finding{it.PagePos, fmt.Sprintf("data-page names %s, which is no page (%s.html)", it.Page, it.Page), "Name a page file of this frontend directory"})
		}
	}
	return out
}
