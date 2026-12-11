//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml10PrefillSource — data-prefill이 같은 페이지의 data-fetch를 가리키는가
package stml

import "fmt"

// stml10PrefillSource reports a data-prefill naming no data-fetch of the
// same page: the form would have no response to start from.
func stml10PrefillSource(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		ops := pageFetchOps(p)
		for _, el := range pageElements(p) {
			if el.Prefill != nil && !ops[el.Prefill.Name] {
				out = append(out, finding{Pos: el.Prefill.Pos, Message: fmt.Sprintf("data-prefill %q is not a data-fetch of this page", el.Prefill.Name), Advice: "Name a data-fetch on this page, or add the fetch"})
			}
		}
	}
	return out
}
