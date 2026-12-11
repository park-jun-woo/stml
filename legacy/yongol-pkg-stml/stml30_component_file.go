//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml30ComponentFile — data-component 이름마다 components/<이름>.tsx가 있는가(계약 전용 페이지 안은 제외)
package stml

import (
	"fmt"
	"slices"
)

// stml30ComponentFile reports an island whose component has no
// components/<Name>.tsx in the frontend directory (legacy TM-09). Islands
// on a contract-only page are left to STL-005: that page's React lives
// outside the specs.
func stml30ComponentFile(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		c := v.El.Component
		if c == nil || v.Page != nil && contractPage(v.Page) || slices.Contains(site.Components, c.Name) {
			continue
		}
		out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("component %q has no %s/%s.tsx", c.Name, ComponentsDir, c.Name), Advice: "Add the component file, or fix the name"})
	}
	return out
}
