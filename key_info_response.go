//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what keyInfo.response — 응답 키인지(fetch·action이 쓴다)
package stml

// response reports whether k is a response key: some fetch or action
// writes it.
func (k *keyInfo) response() bool {
	for _, w := range k.Writers {
		if w.El.Kind == KindFetch || w.El.Kind == KindAction {
			return true
		}
	}
	return false
}
