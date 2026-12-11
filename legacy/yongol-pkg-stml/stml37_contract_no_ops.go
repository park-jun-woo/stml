//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml37ContractNoOps — 계약 전용 페이지가 호출하는 op(data-fetch·data-action·data-uses)를 하나도 선언하지 않았는가(권고)
package stml

import "fmt"

// stml37ContractNoOps reports a contract-only page that declares no
// operation: its contract says nothing a cross check could hold the hand
// React to.
func stml37ContractNoOps(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		if !contractPage(p) {
			continue
		}
		n := 0
		for _, el := range pageElements(p) {
			if el.Fetch != nil || el.Action != nil || len(el.Uses) > 0 {
				n++
			}
		}
		if n == 0 {
			out = append(out, finding{Pos: rootPos(p), Message: fmt.Sprintf("contract-only page %q declares no operation", p.Name), Advice: "Declare what the component calls: data-fetch, data-action or data-uses"})
		}
	}
	return out
}
