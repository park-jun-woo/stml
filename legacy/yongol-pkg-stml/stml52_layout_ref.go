//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml52LayoutRef — 페이지 뿌리·사이트맵 블록의 data-layout이 있는 레이아웃인가
package stml

import "fmt"

// stml52LayoutRef reports a data-layout (page root or sitemap nav block)
// naming no layout of layouts/ (legacy TM-11, TM-41).
func stml52LayoutRef(site *Site) []finding {
	var out []finding
	refs := []*Ref{}
	for _, p := range site.Pages {
		if r := p.Root(); r != nil {
			refs = append(refs, r.Layout)
		}
	}
	if site.Sitemap != nil {
		for _, nav := range site.Sitemap.Navs {
			refs = append(refs, nav.Layout)
		}
	}
	for _, r := range refs {
		if r != nil && site.Layout(r.Name) == nil {
			out = append(out, finding{Pos: r.Pos, Message: fmt.Sprintf("data-layout %q is not a layout in %s/", r.Name, LayoutsDir), Advice: "Add the layout file or fix the name"})
		}
	}
	return out
}
