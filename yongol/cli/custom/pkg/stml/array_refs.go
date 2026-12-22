//ff:func feature=stml type=util control=iteration dimension=1
//ff:what arrayRefs — 배열 값들 안의 ctx 참조
package stml

// arrayRefs returns the ctx references inside the values of an array.
func arrayRefs(values []Value) []*CtxRef {
	var refs []*CtxRef
	for _, v := range values {
		refs = append(refs, valueRefs(v)...)
	}
	return refs
}
