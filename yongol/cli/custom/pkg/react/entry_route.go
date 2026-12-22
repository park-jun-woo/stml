//ff:func feature=react type=util control=sequence
//ff:what entryRoute — 사이트의 로그인 전 첫 화면 경로(EntryIndex 페이지 경로, 없으면 "/")
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// entryRoute is where the app goes after sign-out.
func entryRoute(site *stml.Site) string {
	if p := pageByName(site, site.EntryIndex); p != nil {
		return p.Route
	}
	return "/"
}
