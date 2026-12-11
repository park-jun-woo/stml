//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml08OutsideContainer — 검색 입력(data-param)이 <search> 밖에, 확인 입력이 확인 대화상자 밖에 있는가
package stml

// stml08OutsideContainer reports a search control (data-param) outside a
// <search data-for>, and a data-confirm-input outside a
// <dialog data-confirm>: neither has anything to feed.
func stml08OutsideContainer(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.QueryParam != nil && !hasAncestor(v.Anc, func(a *Element) bool { return a.SearchFor != nil }) {
			out = append(out, finding{Pos: v.El.QueryParam.Pos, Message: "data-param sits outside a <search data-for>", Advice: "Put the control inside the <search> of the list it filters"})
		}
		if v.El.ConfirmInput && !hasAncestor(v.Anc, func(a *Element) bool { return a.Tag == "dialog" && a.Confirm != nil }) {
			out = append(out, finding{Pos: v.El.Pos, Message: "data-confirm-input sits outside a <dialog data-confirm>", Advice: "Put it inside the confirmation dialog"})
		}
	}
	return out
}
