//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml66AccessConflict — 페이지 뿌리 data-access와 사이트맵이 주는 data-access가 다른가
package stml

import "fmt"

// stml66AccessConflict reports a page whose root data-access differs from
// the access the sitemap gives it: the same decision stated twice, in
// contradiction.
func stml66AccessConflict(site *Site) []finding {
	var out []finding
	given := sitemapAccess(site)
	for _, p := range site.Pages {
		r, s := p.Root(), given[p.Name]
		if r == nil || r.Access == nil || s == nil || *r.Access == (Access{Kind: s.Kind, Purpose: s.Purpose, Pos: r.Access.Pos}) {
			continue
		}
		out = append(out, finding{Pos: r.Access.Pos, Message: fmt.Sprintf("data-access %q here, but the sitemap gives page %q %q (line %d)", accessText(r.Access), p.Name, accessText(s), s.Pos.Line), Advice: "Declare it in one place"})
	}
	return out
}
