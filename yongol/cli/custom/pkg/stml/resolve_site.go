//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what resolveSite — 사이트맵으로 페이지의 유효 레이아웃·접근·역할을 정하고 진입·로그인 뒤 첫 화면을 채운다
package stml

// resolveSite fills the effective Layout, Access and Roles of every page
// (the page root's own attribute wins, then its sitemap item, the item's
// ancestors and its block) and Site.EntryIndex / Site.HomeIndex.
func resolveSite(site *Site) {
	if site.Sitemap == nil {
		return
	}
	places := map[string]place{}
	for _, b := range site.Sitemap.Blocks {
		placeItems(b.Items, place{Layout: b.Layout, Access: b.Access, Roles: b.Roles}, places)
		setIndex(site, b)
	}
	for _, p := range site.Pages {
		if pl, ok := places[p.Name]; ok {
			applyPlace(p, pl)
		}
	}
}
