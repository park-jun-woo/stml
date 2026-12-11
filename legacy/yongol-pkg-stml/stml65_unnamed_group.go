//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml65UnnamedGroup — 페이지도 외부 링크도 아닌 사이트맵 항목에 이름 글자가 없는가(권고)
package stml

// stml65UnnamedGroup reports a group entry (no data-page, no link) without
// a label: the menu would show an empty header.
func stml65UnnamedGroup(site *Site) []finding {
	var out []finding
	for _, it := range sitemapItems(site) {
		if it.Page == nil && it.Href == nil && it.Label == "" {
			out = append(out, finding{Pos: it.Pos, Message: "a sitemap group without a label", Advice: "Write the group name as the <li> text"})
		}
	}
	return out
}
