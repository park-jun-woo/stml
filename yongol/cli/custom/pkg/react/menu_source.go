//ff:func feature=react type=generator control=iteration dimension=1
//ff:what menuSource — 사이트맵 메뉴의 MenuSource[] TS 식(그 레이아웃의 블록들, 없으면 모든 블록)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// menuSource writes the sitemap menu shown in layout as a MenuSource[]
// literal: the blocks with data-layout=layout, or every block when none has.
func menuSource(site *stml.Site, layout string) string {
	if site.Sitemap == nil {
		return "[]"
	}
	var mine, all []*stml.SitemapItem
	for _, block := range site.Sitemap.Blocks {
		all = append(all, block.Items...)
		if block.Layout == layout {
			mine = append(mine, block.Items...)
		}
	}
	if len(mine) == 0 {
		mine = all
	}
	return menuItems(site, mine, 0)
}
