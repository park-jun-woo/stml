//ff:func feature=stml type=util control=iteration dimension=1
//ff:what splitPieces — 값을 구분자로 나눠 공백을 뺀 조각과 위치를 돌려준다(구분자 ""는 공백)
package stml

import "strings"

// splitPieces splits value at sep ("" splits at whitespace) and returns
// every part trimmed, with its offset. Empty parts are kept so callers can
// report "a, , b".
func splitPieces(value, sep string) []piece {
	if sep == "" {
		return fieldPieces(value)
	}
	var out []piece
	start := 0
	for _, part := range strings.Split(value, sep) {
		lead := len(part) - len(strings.TrimLeft(part, " \t\r\n\f"))
		out = append(out, piece{text: strings.TrimSpace(part), off: start + lead})
		start += len(part) + len(sep)
	}
	return out
}
