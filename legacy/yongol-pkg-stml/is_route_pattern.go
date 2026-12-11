//ff:func feature=stml type=util control=sequence
//ff:what isRoutePattern — 경로 패턴("/a/:X/:Y?")인가
package stml

// isRoutePattern reports whether v is a route pattern: "/" or segments of
// lower-case literals and ":Name" / ":Name?" parameters.
func isRoutePattern(v string) bool {
	return routeRe.MatchString(v)
}
