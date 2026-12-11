//ff:func feature=stml type=util control=iteration dimension=1
//ff:what readsSort — data-fetch 요소가 쿼리 sort를 파라미터로 읽는가
package stml

// readsSort reports whether the fetch element el passes query.sort to its
// operation: the query a data-sort-key header writes.
func readsSort(el *Element) bool {
	for _, p := range el.Params {
		if p.Source.Kind == SourceQuery && p.Source.Name == SortQuery {
			return true
		}
	}
	return false
}
