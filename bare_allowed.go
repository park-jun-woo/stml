//ff:func feature=stml type=rule control=selection
//ff:what bareAllowed — 요소 종류가 맨 ctx 참조 블록을 받는지(out: fetch·action, in: action)
package stml

// bareAllowed reports whether a block of an element of kind may be a bare
// ctx reference: data-out of a fetch or action (the whole response body),
// data-in of an action (the whole event value as request body). Elements
// that take no block at all are reported by the host rule, not here.
func bareAllowed(kind Kind, out bool) bool {
	switch kind {
	case KindFetch:
		return out
	case KindComponent:
		return false
	}
	return true
}
