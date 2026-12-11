//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml71UnusedLayout — 어느 페이지·사이트맵 블록도 이름 대지 않는 레이아웃(모든 페이지가 레이아웃을 스스로 정했을 때만)
package stml

import "fmt"

// stml71UnusedLayout reports a layout no page renders in and no sitemap
// block names (legacy TM-13). It speaks only when every page names its
// layout itself (root or sitemap block data-layout): a page naming none
// renders in the manifest's frontend.defaultLayout, which may be the
// layout in question, and that is a cross check.
func stml71UnusedLayout(site *Site) []finding {
	byPage := pageLayoutNames(site)
	if len(site.Pages) == 0 || len(byPage) < len(site.Pages) {
		return nil
	}
	used := map[string]bool{}
	for _, name := range byPage {
		used[name] = true
	}
	for _, nav := range sitemapNavs(site) {
		if nav.Layout != nil {
			used[nav.Layout.Name] = true
		}
	}
	var out []finding
	for _, l := range site.Layouts {
		if !used[l.Name] {
			out = append(out, finding{Pos: layoutPos(l), Message: fmt.Sprintf("layout %q is used by no page and no sitemap block", l.Name), Advice: fmt.Sprintf("Name it with data-layout=%q on a page root or a <nav data-sitemap>, or delete layouts/%s.html", l.Name, l.Name)})
		}
	}
	return out
}
