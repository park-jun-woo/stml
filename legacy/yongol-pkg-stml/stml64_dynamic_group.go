//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml64DynamicGroup — 동적 메뉴 그룹이 fetch·each·link·label-field를 모두 갖고, 공개 진입 블록 밖에 있는가
package stml

import "strings"

// stml64DynamicGroup reports a dynamic menu group missing part of its
// vocabulary (legacy TM-48, TM-30) or sitting in a data-entry block, where
// signed-out visitors cannot load the list.
func stml64DynamicGroup(site *Site) []finding {
	var out []finding
	if site.Sitemap == nil {
		return nil
	}
	for _, nav := range site.Sitemap.Navs {
		for _, it := range flattenItems(nav.Items) {
			g := it.Group
			if g == nil {
				continue
			}
			if missing := groupMissing(g); len(missing) > 0 {
				out = append(out, finding{Pos: g.Pos, Message: "a dynamic menu group needs " + strings.Join(missing, ", "), Advice: "Declare data-fetch, data-each, data-link and data-label-field together"})
			}
			if nav.Entry {
				out = append(out, finding{Pos: g.Pos, Message: "a dynamic menu group in a data-entry block", Advice: "Move it to a block for signed-in users"})
			}
		}
	}
	return out
}
