//ff:func feature=react type=generator control=iteration dimension=1
//ff:what routerFile — src/router.tsx(라우트 묶음, 접근 가드, "/" 이동)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// routerFile writes src/router.tsx: one guarded route per access group, the
// layout routes inside it, and "/" sent to the first screen when no page
// takes "/".
func routerFile(site *stml.Site) ([]byte, error) {
	imp := &imports{}
	imp.add("react-router", "createBrowserRouter")
	var routes strings.Builder
	redirect := needsRootRedirect(site)
	if redirect {
		routes.WriteString("  { path: \"/\", element: <RootRedirect /> },\n")
	}
	guarded := false
	for _, g := range routeGroups(site) {
		code, used, err := groupRoute(site, g, imp)
		if err != nil {
			return nil, err
		}
		guarded = guarded || used
		routes.WriteString(code)
	}
	var b strings.Builder
	b.WriteString(generatedHeader)
	b.WriteString(routerPrelude(site, imp, guarded, redirect))
	b.WriteString("export const router = createBrowserRouter([\n" + routes.String() + "]);\n")
	return []byte(b.String()), nil
}
