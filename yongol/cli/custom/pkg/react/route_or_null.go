//ff:func feature=react type=util control=sequence
//ff:what routeOrNull — 페이지 경로의 TS 글자 식(없는 페이지면 null)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// routeOrNull writes the route of page as a TS string, or null.
func routeOrNull(site *stml.Site, page string) string {
	if p := pageByName(site, page); p != nil {
		return jsString(p.Route)
	}
	return "null"
}
