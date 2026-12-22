//ff:func feature=stml type=util control=sequence
//ff:what indexAnyFrom — from부터 set의 바이트가 처음 나오는 위치, 없으면 len(raw)
package stml

import "bytes"

// indexAnyFrom returns the index of the first byte of raw at or after from
// that is in set, or len(raw) when there is none.
func indexAnyFrom(raw []byte, from int, set string) int {
	if from >= len(raw) {
		return len(raw)
	}
	i := bytes.IndexAny(raw[from:], set)
	if i < 0 {
		return len(raw)
	}
	return from + i
}
