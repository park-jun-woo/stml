//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml12SearchTarget — <search data-for>가 이 페이지의 data-fetch를 가리키고, 그 안 data-param마다 그 fetch가 query.<이름>으로 읽는가
package stml

import "fmt"

// stml12SearchTarget reports a <search data-for> naming no data-fetch of
// the page, and a search control whose query name that fetch does not
// read: typing into it would change nothing.
func stml12SearchTarget(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		ops := pageFetchOps(p)
		for _, el := range pageElements(p) {
			if el.SearchFor == nil {
				continue
			}
			if !ops[el.SearchFor.Name] {
				out = append(out, finding{Pos: el.SearchFor.Pos, Message: fmt.Sprintf("data-for %q is not a data-fetch of this page", el.SearchFor.Name), Advice: "Name the data-fetch the search filters"})
				continue
			}
			out = append(out, unreadControls(el, fetchQueryReads(p, el.SearchFor.Name))...)
		}
	}
	return out
}
