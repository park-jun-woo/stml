//ff:func feature=react type=generator control=iteration dimension=1
//ff:what menuItems — 사이트맵 항목들을 MenuSource 배열 식으로(data-menu="false" 항목은 뺀다)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// menuItems writes items as a MenuSource[] literal at the given depth.
func menuItems(site *stml.Site, items []*stml.SitemapItem, depth int) string {
	var parts []string
	for _, item := range items {
		if s := menuItem(site, item, depth+1); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return "[]"
	}
	pad := strings.Repeat("  ", depth)
	return "[\n" + strings.Join(parts, "") + pad + "]"
}
