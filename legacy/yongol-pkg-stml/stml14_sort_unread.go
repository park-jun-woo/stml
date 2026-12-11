//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml14SortUnread — 정렬 머리글(data-sort-key)·기본 정렬(data-default-sort)의 fetch가 query.sort를 읽는가
package stml

import "fmt"

// stml14SortUnread reports a data-sort-key whose enclosing data-fetch, and
// a data-default-sort whose data-fetch, does not pass query.sort to its
// operation: the sort would change nothing.
func stml14SortUnread(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.DefaultSort != nil && v.El.Fetch != nil && !readsSort(v.El) {
			out = append(out, finding{Pos: v.El.DefaultSort.Key.Pos, Message: fmt.Sprintf("data-fetch %q does not read query.%s, so data-default-sort has no effect", v.El.Fetch.Name, SortQuery), Advice: fmt.Sprintf("Add data-param-<arg>=\"query.%s\" to the fetch", SortQuery)})
		}
		f := nearest(v.Anc, func(a *Element) bool { return a.Fetch != nil })
		if v.El.SortKey != nil && f != nil && !readsSort(f) {
			out = append(out, finding{Pos: v.El.SortKey.Pos, Message: fmt.Sprintf("data-fetch %q does not read query.%s, so the header cannot sort", f.Fetch.Name, SortQuery), Advice: fmt.Sprintf("Add data-param-<arg>=\"query.%s\" to the fetch", SortQuery)})
		}
	}
	return out
}
