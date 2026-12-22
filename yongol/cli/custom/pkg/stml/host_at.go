//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what hostAt — 요소 하나의 속성마다 자리가 맞는지 본다
package stml

import "fmt"

// hostAt reports the attributes of el that el does not host.
func hostAt(s *scope, el *Element) []finding {
	var out []finding
	for _, a := range el.Attrs {
		if ok, host := hostOK(s, el, a.Name); !ok {
			out = append(out, finding{a.Pos, fmt.Sprintf("%s goes on %s", a.Name, host), "Move it to " + host})
		}
	}
	return out
}
