//ff:func feature=stml type=util control=iteration dimension=1
//ff:what readsPath — 요소 data-in이 ctx[key][field]를 읽는지
package stml

// readsPath reports whether the data-in of el reads ctx[key][field].
func readsPath(el *Element, key, field string) bool {
	for _, r := range blockRefs(el.In) {
		if len(r.Path) == 2 && r.Path[0] == key && r.Path[1] == field {
			return true
		}
	}
	return false
}
