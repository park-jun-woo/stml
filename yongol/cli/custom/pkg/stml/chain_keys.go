//ff:func feature=stml type=util control=iteration dimension=1
//ff:what chainKeys — 블록이 가리키는 키 중 사슬을 이루는 것(예약 키·이벤트 키가 아닌 것)
package stml

import "slices"

// chainKeys returns the non-reserved, non-event keys b refers to.
func chainKeys(s *scope, b *Block) []string {
	var keys []string
	for _, r := range blockRefs(b) {
		name := r.Path[0]
		if !reservedKeys[name] && !s.isEvent(name) && !slices.Contains(keys, name) {
			keys = append(keys, name)
		}
	}
	return keys
}
