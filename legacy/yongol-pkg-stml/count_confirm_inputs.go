//ff:func feature=stml type=util control=iteration dimension=1
//ff:what countConfirmInputs — 요소 아래 data-confirm-input 개수
package stml

// countConfirmInputs counts the data-confirm-input elements below el.
func countConfirmInputs(el *Element) int {
	n := 0
	for _, e := range subtree(el) {
		if e.ConfirmInput {
			n++
		}
	}
	return n
}
