//ff:func feature=react type=generator control=sequence
//ff:what groupRoute — 라우트 묶음 하나(가드 → 레이아웃 → 페이지들). public·역할 없음이면 가드 없이, 레이아웃 없으면 페이지를 바로
package react

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// groupRoute writes the routes of one group. guarded reports whether it
// used Guard.
func groupRoute(site *stml.Site, g routeGroup, imp *imports) (code string, guarded bool, err error) {
	guarded = g.Access != "" || len(g.Roles) > 0
	depth := 1
	if guarded {
		depth = 3
	}
	if g.Layout != "" {
		if !slices.ContainsFunc(site.Layouts, func(l *stml.Layout) bool { return l.Name == g.Layout }) {
			return "", false, fmt.Errorf("page %s: layout %q does not exist", g.Pages[0].Name, g.Layout)
		}
		name := layoutComponent(g.Layout)
		imp.add("./layouts/"+name, name)
		code = wrapRoute("<"+name+" />", pageRoutes(g.Pages, imp, depth+2), depth)
	} else {
		code = pageRoutes(g.Pages, imp, depth)
	}
	if guarded {
		guard := "<Guard access=" + jsString(g.Access) + " roles={" + quoteList(g.Roles) + "} />"
		code = wrapRoute(guard, code, 1)
	}
	return code, guarded, nil
}
