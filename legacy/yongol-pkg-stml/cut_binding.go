//ff:func feature=stml type=util control=sequence
//ff:what cutBinding — 짝 항목 하나를 화살표 앞뒤 조각(위치 포함)으로 자른다
package stml

import "strings"

// cutBinding splits one mapping item at arrow into the trimmed parts before
// and after it, each with its offset in the attribute value. Without the
// arrow the empty right part sits at the end of the item, inside the value.
func cutBinding(p piece, arrow string) (left, right piece, found bool) {
	before, after, found := strings.Cut(p.text, arrow)
	left = piece{text: strings.TrimSpace(before), off: p.off}
	start := p.off + len(before)
	if found {
		start += len(arrow) + len(after) - len(strings.TrimLeft(after, " \t\r\n\f"))
	}
	right = piece{text: strings.TrimSpace(after), off: start}
	return left, right, found
}
