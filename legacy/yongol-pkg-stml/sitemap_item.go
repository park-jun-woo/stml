//ff:type feature=stml type=model
//ff:what SitemapItem — 사이트맵 <li> 하나(페이지·그룹 이름·외부 링크와 메뉴 속성, 하위 항목)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// SitemapItem is one <li> of the sitemap tree: a page (data-page), a group
// label (direct text only) or an external link (<a href>).
type SitemapItem struct {
	Pos        diagnostic.Pos
	Page       *Ref          // data-page
	Label      string        // direct text
	Href       *Ref          // <a href> child: external link
	Index      bool          // data-index: the "/" target
	Menu       bool          // false when data-menu="false"
	Icon       *Ref          // data-icon
	Roles      []Ref         // data-roles: menu entry visible to these roles only (UX, not security)
	CrumbField *Ref          // data-crumb-field: fetch response field shown as the crumb label
	Access     *Access       // data-access: access of the page or subtree
	Group      *SitemapGroup // dynamic menu group on the nested <ul>
	Children   []*SitemapItem
	Attrs      []Attr // every attribute of the <li>, as written
}
