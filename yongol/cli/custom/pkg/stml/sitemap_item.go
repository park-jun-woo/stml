//ff:type feature=stml type=model
//ff:what SitemapItem — 사이트맵 항목 하나(<li>: 페이지, 외부 링크 또는 그룹)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// SitemapItem is one <li>: a page (Page != ""), an external link (Href !=
// "") or a group (Children). Label is the item's text.
type SitemapItem struct {
	Pos      diagnostic.Pos
	Label    string
	Page     string // data-page
	PagePos  diagnostic.Pos
	Href     string // <a href> inside the item
	Index    bool   // data-index
	Menu     bool   // false when data-menu="false"
	Icon     string // data-icon
	Access   string // data-access
	Roles    []string
	Children []*SitemapItem
}
