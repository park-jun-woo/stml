//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml70Div — 아무 STML 역할 없는 <div>를 썼는가(레이아웃 뿌리, 아일랜드·행동·조회 자리는 제외, 권고)
package stml

// stml70Div reports a <div> that only groups markup: it says nothing about
// what the content is. Exempt are a layout's root wrapper (a layout has one
// root and <body> is not STML) and a div carrying an island, an action or a
// fetch: its role is in the attribute.
func stml70Div(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		el := v.El
		if el.Tag != "div" || v.Page == nil && len(v.Anc) == 0 || el.Component != nil || el.Action != nil || el.Fetch != nil {
			continue
		}
		out = append(out, finding{Pos: el.Pos, Message: "<div> says nothing about its content", Advice: "Use section, article, header, footer, form, ..."})
	}
	return out
}
