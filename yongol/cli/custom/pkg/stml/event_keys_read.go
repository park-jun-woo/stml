//ff:func feature=stml type=util control=iteration dimension=1
//ff:what eventKeysRead — 요소 data-in이 읽는 이벤트 키들(한 키는 한 번)
package stml

import "slices"

// eventKeysRead returns the event keys the data-in of el reads.
func eventKeysRead(s *scope, el *Element) []string {
	var keys []string
	for _, r := range blockRefs(el.In) {
		if s.isEvent(r.Path[0]) && !slices.Contains(keys, r.Path[0]) {
			keys = append(keys, r.Path[0])
		}
	}
	return keys
}
