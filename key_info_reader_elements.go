//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what keyInfo.readerElements — 키를 읽는 요소들(한 요소는 한 번)
package stml

import "slices"

// readerElements returns the elements that read k, each once.
func (k *keyInfo) readerElements() []*Element {
	var els []*Element
	for _, r := range k.Readers {
		if !slices.Contains(els, r.El) {
			els = append(els, r.El)
		}
	}
	return els
}
