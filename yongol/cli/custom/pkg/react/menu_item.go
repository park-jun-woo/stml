//ff:func feature=react type=generator control=sequence
//ff:what menuItem — 사이트맵 항목 하나를 MenuSource 식으로(페이지 → 경로·유효 접근, 외부 링크·그룹 → 자기 접근). 숨김·경로 마디 페이지는 ""
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// menuItem writes one item as "{ label, href, icon, access, roles,
// children }," or "" when it is not in the menu. A page whose route has
// parameters cannot be a menu link.
func menuItem(site *stml.Site, item *stml.SitemapItem, depth int) string {
	if !item.Menu {
		return ""
	}
	href, access, roles := item.Href, item.Access, item.Roles
	if item.Page != "" {
		p := pageByName(site, item.Page)
		if p == nil || strings.Contains(p.Route, ":") {
			return ""
		}
		href, access, roles = p.Route, p.Access, p.Roles
	}
	fields := []string{"label: " + jsString(item.Label)}
	fields = append(fields, menuFields(href, item.Icon, access, roles)...)
	fields = append(fields, "children: "+menuItems(site, item.Children, depth))
	return strings.Repeat("  ", depth) + "{ " + strings.Join(fields, ", ") + " },\n"
}
