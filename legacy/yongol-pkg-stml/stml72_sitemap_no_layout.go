//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml72SitemapNoLayout — 사이트맵이 메뉴를 그리는데 레이아웃이 하나도 없고 아무도 레이아웃을 이름 대지 않음
package stml

import "fmt"

// stml72SitemapNoLayout reports a sitemap whose menu draws at least one
// page while the site has no layout at all and no page or block names one
// (legacy TM-51): the menu and the breadcrumb render in a layout, so they
// would never show. A page or block naming a missing layout is STV-034;
// the manifest's frontend.defaultLayout without a layout is a cross check.
func stml72SitemapNoLayout(site *Site) []finding {
	if site.Sitemap == nil || len(site.Layouts) > 0 || len(pageLayoutNames(site)) > 0 {
		return nil
	}
	for _, nav := range site.Sitemap.Navs {
		if nav.Layout != nil {
			return nil
		}
	}
	n := len(menuPages(site))
	if n == 0 {
		return nil
	}
	pos := site.Sitemap.Navs[0].Pos
	return []finding{{Pos: pos, Message: fmt.Sprintf("the sitemap menu draws %d page(s) but the site has no layout to show it in", n), Advice: "Add layouts/<name>.html with <slot data-outlet></slot> and name it with data-layout on the <nav data-sitemap>"}}
}
