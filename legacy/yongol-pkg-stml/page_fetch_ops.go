//ff:func feature=stml type=util control=iteration dimension=1
//ff:what pageFetchOps — 페이지의 data-fetch operationId 집합
package stml

// pageFetchOps returns the operationIds of every data-fetch on p.
func pageFetchOps(p *Page) map[string]bool {
	ops := map[string]bool{}
	for _, el := range pageElements(p) {
		if el.Fetch != nil {
			ops[el.Fetch.Name] = true
		}
	}
	return ops
}
