//ff:func feature=stml type=util control=iteration dimension=1
//ff:what fieldPieces — 값을 공백으로 나눈 낱말과 위치
package stml

import "strings"

// fieldPieces splits value at runs of whitespace and returns every word
// with its offset.
func fieldPieces(value string) []piece {
	var out []piece
	off := 0
	for _, w := range strings.Fields(value) {
		i := strings.Index(value[off:], w)
		out = append(out, piece{text: w, off: off + i})
		off += i + len(w)
	}
	return out
}
