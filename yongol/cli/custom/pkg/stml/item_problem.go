//ff:func feature=stml type=rule control=selection
//ff:what itemProblem — 사이트맵 항목 하나가 안 되는 까닭, 되면 ""
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// itemProblem says why it is not a page, a link or a group; "" when it is.
func itemProblem(it *SitemapItem) string {
	if !judge(policy.CheckingSTV038, map[string]any{
		"page":     it.Page,
		"href":     it.Href,
		"index":    it.Index,
		"menu":     it.Menu,
		"children": len(it.Children),
	}) {
		return ""
	}
	switch {
	case it.Page != "" && it.Href != "":
		return "item has both data-page and <a href>"
	case it.Page == "" && (it.Index || !it.Menu):
		return "data-index and data-menu go on an item with data-page"
	default:
		return "item names no page, links nowhere and groups nothing"
	}
}
