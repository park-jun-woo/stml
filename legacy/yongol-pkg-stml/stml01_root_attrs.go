//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml01RootAttrs — 페이지 수준 속성(data-route, layout, access, roles, feature, contract)이 뿌리 아닌 요소에 있는가
package stml

import "fmt"

// rootAttrs are the page-level attributes.
var rootAttrs = []string{"data-route", "data-layout", "data-access", "data-roles", "data-feature", "data-contract"}

// stml01RootAttrs reports a page-level attribute on an element that is not
// the page root: a page has one route, layout, access, feature list and
// contract, so they are declared once, on the root.
func stml01RootAttrs(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.Page == nil || v.El == v.Page.Root() {
			continue
		}
		for _, name := range rootAttrs {
			if a, ok := attrOf(v.El, name); ok {
				out = append(out, finding{Pos: a.Pos, Message: fmt.Sprintf("%s is a page-level attribute but sits below the page root", name), Advice: "Move it to the root element (e.g. <main>)"})
			}
		}
	}
	return out
}
