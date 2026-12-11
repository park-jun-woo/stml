//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml51LayoutLogout — 레이아웃에 data-logout이 둘 이상인가(어느 것이 세션을 끝내는지 미정)
package stml

// stml51LayoutLogout reports a second data-logout in one layout: the legacy
// parser silently kept the first.
func stml51LayoutLogout(site *Site) []finding {
	var out []finding
	for _, l := range site.Layouts {
		n := 0
		for _, el := range layoutElements(l) {
			if el.Logout == nil {
				continue
			}
			if n++; n > 1 {
				out = append(out, finding{Pos: el.Logout.Pos, Message: "a second data-logout in this layout", Advice: "A layout ends one session; keep one"})
			}
		}
	}
	return out
}
