//ff:type feature=stml type=model
//ff:what keyUse — ctx 참조 하나의 쓰임(범위, 요소, 참조, 쓰기인지)
package stml

// keyUse is one ctx reference of an element: a read (data-in) or a write
// (data-out).
type keyUse struct {
	Scope *scope
	El    *Element
	Ref   *CtxRef
	Write bool
}
