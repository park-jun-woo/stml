//ff:func feature=stml type=util control=iteration dimension=1
//ff:what appendRouteParams — 요소의 route.* 파라미터를 처음 보는 것만 덧붙인다(선택 단계는 action, 필수 단계는 fetch·options)
package stml

// appendRouteParams appends el's route.<Name> params not seen yet. In the
// required pass (optional false) only data-fetch / data-options elements
// count; in the optional pass only data-action elements.
func appendRouteParams(out []RouteSegment, seen map[string]bool, el *Element, optional bool) []RouteSegment {
	reads := el.Fetch != nil || el.Options != nil
	if optional {
		reads = el.Action != nil
	}
	for _, prm := range el.Params {
		if !reads || prm.Source.Kind != SourceRoute || seen[prm.Source.Name] {
			continue
		}
		seen[prm.Source.Name] = true
		out = append(out, RouteSegment{Name: prm.Source.Name, Optional: optional})
	}
	return out
}
