//ff:func feature=react type=util control=sequence
//ff:what needsRootRedirect — "/"를 첫 화면으로 보내야 하는가(어느 페이지도 "/"가 아니고 첫 화면이 있음)
package react

import (
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// needsRootRedirect reports whether router.tsx sends "/" somewhere.
func needsRootRedirect(site *stml.Site) bool {
	if slices.ContainsFunc(site.Pages, func(p *stml.Page) bool { return p.Route == "/" }) {
		return false
	}
	return pageByName(site, site.EntryIndex) != nil || pageByName(site, site.HomeIndex) != nil
}
