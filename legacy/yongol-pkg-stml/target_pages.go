//ff:func feature=stml type=util control=iteration dimension=1
//ff:what targetPages — 이동 대상(페이지 이름 또는 "/경로")이 닿는 페이지들
package stml

import "strings"

// targetPages returns the pages a navigation target reaches: the page a
// page name names, or every page whose route matches a static path.
func targetPages(site *Site, target string) []*Page {
	if !strings.HasPrefix(target, "/") {
		if p := site.Page(target); p != nil {
			return []*Page{p}
		}
		return nil
	}
	var out []*Page
	for _, p := range site.Pages {
		if matchRoute(RoutePath(p), target) {
			out = append(out, p)
		}
	}
	return out
}
