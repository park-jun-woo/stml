//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what mappingFindings — 짝 목록 하나를 대상 경로 마디와 맞춘다(없는 마디, 생략형 모호, route.* 불가, 두 번 채움, 빠진 필수 마디)
package stml

import "fmt"

// mappingFindings checks one mapping against its target's route: a named
// segment must exist; the elided form ("item.id") needs exactly one
// required segment; route.* is not allowed where there is no own route; a
// segment is filled once; every required segment is filled.
func mappingFindings(m paramMapping) []finding {
	var out []finding
	route := RoutePath(m.Target)
	segs := RouteSegments(route)
	filled := map[string]bool{}
	for _, b := range m.Binds {
		name, msg := bindingSegment(b, segs, m.RouteSource)
		switch {
		case msg != "":
			out = append(out, finding{Pos: b.From.Pos, Message: fmt.Sprintf("%s: %s (target %q is mounted at %s)", m.Attr, msg, m.Target.Name, route)})
		case filled[name]:
			out = append(out, finding{Pos: b.From.Pos, Message: fmt.Sprintf("%s fills :%s twice", m.Attr, name)})
		}
		filled[name] = true
	}
	for _, s := range segs {
		if !s.Optional && !filled[s.Name] {
			out = append(out, finding{Pos: m.Pos, Message: fmt.Sprintf("required segment :%s of %s (page %q) is not filled", s.Name, route, m.Target.Name), Advice: fmt.Sprintf("Add %s=\"<source> -> %s\"", m.Attr, s.Name)})
		}
	}
	return out
}
