//ff:func feature=stml type=util control=selection
//ff:what bindingSegment — 짝 하나가 채우는 대상 마디 이름(생략형이면 유일한 필수 마디), 안 되면 이유
package stml

import "fmt"

// bindingSegment returns the segment b fills, or why it cannot: a route.*
// source where none is allowed, a named segment not in segs, or the elided
// form when segs does not have exactly one required segment.
func bindingSegment(b Binding, segs []RouteSegment, routeSource bool) (string, string) {
	required := requiredSegments(segs)
	switch {
	case b.From.Kind == SourceRoute && !routeSource:
		return "", fmt.Sprintf("route.%s has no route here (layouts and the sitemap render on every page)", b.From.Name)
	case b.To.Name != "" && !hasSegment(segs, b.To.Name):
		return "", fmt.Sprintf(":%s is not a segment of the target route", b.To.Name)
	case b.To.Name != "":
		return b.To.Name, ""
	case len(required) != 1:
		return "", fmt.Sprintf("the short form needs exactly one required segment, the target has %d", len(required))
	default:
		return required[0], ""
	}
}
