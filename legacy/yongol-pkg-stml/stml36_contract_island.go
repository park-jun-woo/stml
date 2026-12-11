//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml36ContractIsland — 계약 전용 페이지 안에 아일랜드가 있는가(권고, 페이지 전체가 이미 손 React)
package stml

import "fmt"

// stml36ContractIsland reports an island on a contract-only page: the whole
// page is already hand-written React, so the island adds a second boundary
// without generating anything.
func stml36ContractIsland(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.Page != nil && v.El.Component != nil && contractPage(v.Page) {
			out = append(out, finding{Pos: v.El.Component.Pos, Message: fmt.Sprintf("island %q on a contract-only page", v.El.Component.Name), Advice: "Declare what it calls with data-fetch / data-action / data-uses on the page instead"})
		}
	}
	return out
}
