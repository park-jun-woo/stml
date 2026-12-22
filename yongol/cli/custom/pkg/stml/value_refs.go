//ff:func feature=stml type=util control=selection
//ff:what valueRefs — 값 하나 안의 ctx 참조(중첩 객체·배열 안까지)
package stml

// valueRefs returns the ctx references inside v, nested values included.
func valueRefs(v Value) []*CtxRef {
	switch v.Kind {
	case ValueRef:
		return []*CtxRef{v.Ref}
	case ValueObject:
		return blockRefs(&Block{Entries: v.Object})
	case ValueArray:
		return arrayRefs(v.Array)
	}
	return nil
}
