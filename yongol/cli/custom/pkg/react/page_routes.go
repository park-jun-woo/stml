//ff:func feature=react type=generator control=iteration dimension=1
//ff:what pageRoutes — 페이지마다 라우트 항목 줄({ path, element: <XPage /> })과 그 import
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// pageRoutes writes one route object per page at the given depth.
func pageRoutes(pages []*stml.Page, imp *imports, depth int) string {
	pad := strings.Repeat("  ", depth)
	var b strings.Builder
	for _, p := range pages {
		name := pageComponent(p.Name)
		imp.add("./pages/"+name, name)
		b.WriteString(pad + "{ path: " + jsString(p.Route) + ", element: <" + name + " /> },\n")
	}
	return b.String()
}
