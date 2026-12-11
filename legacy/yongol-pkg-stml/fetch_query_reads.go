//ff:func feature=stml type=util control=iteration dimension=2
//ff:what fetchQueryReads — 페이지에서 그 op의 data-fetch가 query.*로 읽는 쿼리 이름 집합
package stml

// fetchQueryReads returns the query names the data-fetch elements of op on
// p read through query.<name> params.
func fetchQueryReads(p *Page, op string) map[string]bool {
	names := map[string]bool{}
	for _, el := range pageElements(p) {
		if el.Fetch == nil || el.Fetch.Name != op {
			continue
		}
		for _, prm := range el.Params {
			if prm.Source.Kind == SourceQuery {
				names[prm.Source.Name] = true
			}
		}
	}
	return names
}
