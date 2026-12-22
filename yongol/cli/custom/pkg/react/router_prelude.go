//ff:func feature=react type=generator control=sequence
//ff:what routerPrelude — router.tsx의 import 줄, ENTRY·HOME 상수, 쓰는 Guard·RootRedirect 원문
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// routerPrelude writes what comes before the route table.
func routerPrelude(site *stml.Site, imp *imports, guarded, redirect bool) string {
	const rr, rt = "react-router", "./stml/runtime"
	if guarded || redirect {
		imp.add(rr, "Navigate")
		imp.add(rt, "useSessionStatus")
	}
	if guarded {
		imp.add(rr, "Outlet")
		imp.add(rr, "useLocation")
		imp.add(rt, "useClaims")
		imp.add(rt, "hasRole")
	}
	var b strings.Builder
	b.WriteString(imp.render())
	if !guarded && !redirect {
		return b.String() + "\n"
	}
	b.WriteString("\n/** First screen before sign-in (sitemap data-entry block data-index). */\n")
	b.WriteString("const ENTRY = " + routeOrNull(site, site.EntryIndex) + " as string | null;\n")
	b.WriteString("/** First screen after sign-in (data-index of the other blocks). */\n")
	b.WriteString("const HOME = " + routeOrNull(site, site.HomeIndex) + " as string | null;\n\n")
	if guarded {
		b.WriteString(guardSource + "\n")
	}
	if redirect {
		b.WriteString(rootRedirectSource + "\n")
	}
	return b.String()
}
