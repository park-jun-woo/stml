//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml53NavWithSitemap — sitemap.html이 있는데 레이아웃에 data-nav가 남아 있는가(메뉴 원본이 둘)
package stml

// stml53NavWithSitemap reports a layout data-nav while sitemap.html exists
// (legacy TM-44): the menu is derived from the sitemap, so the layout menu
// would be a second, drifting truth.
func stml53NavWithSitemap(site *Site) []finding {
	var out []finding
	if site.Sitemap == nil {
		return nil
	}
	for _, v := range walkSite(site) {
		if v.El.Nav != nil {
			out = append(out, finding{Pos: v.El.Nav.Pos, Message: "data-nav in a layout while sitemap.html declares the menu", Advice: "Move the entry to sitemap.html; the layout keeps only the menu's place"})
		}
	}
	return out
}
