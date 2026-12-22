//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what placeItems — 항목들에 물려받은 값을 내려 주며 페이지마다 첫 자리를 기록한다(항목 값이 조상 값을 이긴다)
package stml

// placeItems records, for every page of items not placed yet, the place
// it inherits from its ancestors (up) with its own access and roles on
// top.
func placeItems(items []*SitemapItem, up place, out map[string]place) {
	for _, it := range items {
		p := up
		if it.Access != "" {
			p.Access = it.Access
		}
		if len(it.Roles) > 0 {
			p.Roles = it.Roles
		}
		if _, seen := out[it.Page]; it.Page != "" && !seen {
			out[it.Page] = p
		}
		placeItems(it.Children, p, out)
	}
}
