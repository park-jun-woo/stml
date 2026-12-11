//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml73UnreachablePage — 사이트맵 색인이 있을 때 어느 뿌리에서도 이동으로 닿지 않는 페이지
package stml

import "fmt"

// stml73UnreachablePage reports a page no root leads to (legacy TM-43).
// It speaks only when the sitemap names the index (data-index): without
// one the entry is the manifest's frontend.index, and that is a cross
// check.
func stml73UnreachablePage(site *Site) []finding {
	if !hasSitemapIndex(site) {
		return nil
	}
	seen := reachedPages(reachRoots(site), reachEdges(site))
	var out []finding
	for _, p := range site.Pages {
		if !seen[p] {
			out = append(out, finding{Pos: rootPos(p), Message: fmt.Sprintf("page %q is reached from no menu entry, index, entry block or link", p.Name), Advice: "Link to it (data-link, data-nav, data-redirect), list it in the sitemap menu, or delete it"})
		}
	}
	return out
}
