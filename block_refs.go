//ff:func feature=stml type=util control=iteration dimension=1
//ff:what blockRefs — 블록 안의 모든 ctx 참조(맨 참조, 항목 값, 중첩 값 안까지)를 쓴 순서대로
package stml

// blockRefs returns every ctx reference of b in written order: the bare
// reference, or the references inside the entries' values. A nil block has
// none.
func blockRefs(b *Block) []*CtxRef {
	if b == nil {
		return nil
	}
	if b.Whole != nil {
		return []*CtxRef{b.Whole}
	}
	var refs []*CtxRef
	for _, e := range b.Entries {
		refs = append(refs, valueRefs(e.Value)...)
	}
	return refs
}
