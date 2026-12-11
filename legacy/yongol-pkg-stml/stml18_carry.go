//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml18Carry — data-carry가 페이지 이름 redirect와 함께 쓰였고, carry.<이름>을 읽는 페이지마다 그 값을 넘기는 분기가 있는가
package stml

import "fmt"

// stml18Carry reports a data-carry without a page-name data-redirect (no
// page receives it) and a carry.<name> read on a page no redirect carries
// that name to (always empty).
func stml18Carry(site *Site) []finding {
	var out []finding
	carried := map[string]bool{}
	for _, v := range walkSite(site) {
		for _, c := range v.El.Carry {
			if v.El.Redirect == nil || !isPageName(v.El.Redirect.Name) {
				out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("data-carry %q has no page to go to", c.Name), Advice: "Pair it with data-redirect=\"<page name>\" on the same element"})
				continue
			}
			carried[v.El.Redirect.Name+"\x00"+c.Name] = true
		}
	}
	for _, p := range site.Pages {
		out = append(out, uncarried(p, carried)...)
	}
	return out
}
