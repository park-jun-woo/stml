//ff:func feature=stml type=util control=iteration dimension=1
//ff:what staticTargetFound — 고정 경로가 "/"이거나 어떤 페이지 경로에 맞는가
package stml

// staticTargetFound reports whether the static path is "/" or matches the
// route of some page.
func staticTargetFound(site *Site, path string) bool {
	if path == "/" {
		return true
	}
	for _, p := range site.Pages {
		if matchRoute(RoutePath(p), path) {
			return true
		}
	}
	return false
}
