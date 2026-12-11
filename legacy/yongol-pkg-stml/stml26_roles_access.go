//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml26RolesAccess — 페이지 뿌리·사이트맵 항목에 data-roles와 auth 아닌 data-access가 함께 있는가
package stml

import "fmt"

// stml26RolesAccess reports data-roles next to a data-access other than
// auth on a page root or a sitemap entry: a role exists only for a
// signed-in user, so the two declarations contradict each other.
func stml26RolesAccess(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		if r := p.Root(); r != nil && rolesConflict(r.Roles, r.Access) {
			out = append(out, finding{Pos: r.Access.Pos, Message: fmt.Sprintf("data-roles with data-access %q", r.Access.Kind), Advice: "Roles need data-access=\"auth\""})
		}
	}
	for _, it := range sitemapItems(site) {
		if rolesConflict(it.Roles, it.Access) {
			out = append(out, finding{Pos: it.Access.Pos, Message: fmt.Sprintf("data-roles with data-access %q", it.Access.Kind), Advice: "Roles need data-access=\"auth\""})
		}
	}
	return out
}
