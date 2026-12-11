//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml45RedirectTarget — data-redirect가 풀리는가(페이지 이름은 있는 페이지, 고정 경로는 어떤 페이지 경로), 고정 경로에 data-redirect-params가 붙지 않았는가
package stml

import "strings"

// stml45RedirectTarget reports a data-redirect that does not resolve
// (legacy TM-26) and data-redirect-params on a static path (TM-33): only a
// page name has segments to fill.
func stml45RedirectTarget(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		r := v.El.Redirect
		if r == nil {
			continue
		}
		if msg := targetProblem(site, r.Name); msg != "" {
			out = append(out, finding{Pos: r.Pos, Message: "data-redirect: " + msg, Advice: "Use a page name, or a path some page is mounted at"})
		}
		if strings.HasPrefix(r.Name, "/") && len(v.El.RedirectParams) > 0 {
			out = append(out, finding{Pos: v.El.RedirectParams[0].From.Pos, Message: "data-redirect-params with a static path: there are no segments to fill", Advice: "Redirect to a page name instead"})
		}
	}
	return out
}
