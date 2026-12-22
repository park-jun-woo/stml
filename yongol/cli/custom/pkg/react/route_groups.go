//ff:func feature=react type=generator control=iteration dimension=1
//ff:what routeGroups — 페이지를 (레이아웃, 접근, 역할)로 묶는다(묶음은 키 순, 안의 페이지는 이름 순)
package react

import (
	"sort"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// routeGroups groups the pages by layout, access and roles. Site.Pages is
// sorted by name, and the groups are sorted by their key.
func routeGroups(site *stml.Site) []routeGroup {
	byKey := map[string]*routeGroup{}
	var keys []string
	for _, p := range site.Pages {
		access := p.Access
		if access == "public" {
			access = ""
		}
		key := p.Layout + "\x00" + access + "\x00" + strings.Join(p.Roles, ",")
		g, ok := byKey[key]
		if !ok {
			g = &routeGroup{Layout: p.Layout, Access: access, Roles: p.Roles}
			byKey[key] = g
			keys = append(keys, key)
		}
		g.Pages = append(g.Pages, p)
	}
	sort.Strings(keys)
	out := make([]routeGroup, len(keys))
	for i, key := range keys {
		out[i] = *byKey[key]
	}
	return out
}
