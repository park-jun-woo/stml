//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what uncarried — 페이지가 읽는 carry.<이름> 중 어느 분기도 넘기지 않는 것
package stml

import "fmt"

// uncarried reports every carry.<name> source on p that no redirect to p
// carries (carried holds "<page>\x00<name>").
func uncarried(p *Page, carried map[string]bool) []finding {
	var out []finding
	for _, s := range pageSources(p) {
		if s.Kind == SourceCarry && !carried[p.Name+"\x00"+s.Name] {
			out = append(out, finding{Pos: s.Pos, Message: fmt.Sprintf("carry.%s is read but no redirect to page %q carries it", s.Name, p.Name), Advice: "Add data-carry=\"" + s.Name + "\" to the outcome that redirects here"})
		}
	}
	return out
}
