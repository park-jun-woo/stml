//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml67CrumbWithoutFetch — 사이트맵 data-crumb-field 페이지에 data-fetch가 있는가(이름표를 읽을 응답이 없다)
package stml

import "fmt"

// stml67CrumbWithoutFetch reports a data-crumb-field on an entry whose page
// declares no data-fetch (legacy TM-50 (a)): the crumb label is read from
// the page's first fetch, so it could never fill. Whether the field is in
// that response is a cross check (STML ↔ OpenAPI).
func stml67CrumbWithoutFetch(site *Site) []finding {
	var out []finding
	for _, it := range sitemapItems(site) {
		if it.CrumbField == nil || it.Page == nil {
			continue
		}
		if p := site.Page(it.Page.Name); p != nil && len(pageFetchOps(p)) == 0 {
			out = append(out, finding{Pos: it.CrumbField.Pos, Message: fmt.Sprintf("data-crumb-field %q: page %q declares no data-fetch", it.CrumbField.Name, p.Name), Advice: "Add the fetch whose response holds the label, or drop data-crumb-field"})
		}
	}
	return out
}
