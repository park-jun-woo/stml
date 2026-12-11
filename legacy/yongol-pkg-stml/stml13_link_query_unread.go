//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml13LinkQueryUnread — data-link-query가 넘기는 쿼리를 대상 페이지가 읽는가
package stml

import "fmt"

// stml13LinkQueryUnread reports a data-link-query item whose query name the
// target page never reads (query.<name>): the value would be dropped.
func stml13LinkQueryUnread(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		target := linkTarget(site, v.El)
		if target == nil {
			continue
		}
		reads := sourceNames(pageSources(target), SourceQuery)
		for _, b := range v.El.LinkQuery {
			if !reads[b.To.Name] {
				out = append(out, finding{Pos: b.To.Pos, Message: fmt.Sprintf("page %q does not read query.%s", target.Name, b.To.Name), Advice: "Read it on the target page (data-param-*=\"query." + b.To.Name + "\") or remove the item"})
			}
		}
	}
	return out
}
