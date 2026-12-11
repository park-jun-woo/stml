//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml50LayoutOutlet — 레이아웃마다 <slot data-outlet>이 꼭 하나 있는가
package stml

import "fmt"

// stml50LayoutOutlet reports a layout without a <slot data-outlet> (pages
// would have nowhere to render) or with more than one (which one is
// undecided).
func stml50LayoutOutlet(site *Site) []finding {
	var out []finding
	for _, l := range site.Layouts {
		n := 0
		for _, el := range layoutElements(l) {
			if !el.Outlet {
				continue
			}
			if n++; n > 1 {
				out = append(out, finding{Pos: el.Pos, Message: "a second <slot data-outlet>", Advice: "A layout has one outlet"})
			}
		}
		if n == 0 {
			out = append(out, finding{Pos: layoutPos(l), Message: fmt.Sprintf("layout %q has no <slot data-outlet>", l.Name), Advice: "Add <slot data-outlet></slot> where pages render"})
		}
	}
	return out
}
