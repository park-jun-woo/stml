//ff:type feature=stml type=model
//ff:what Binding — "원천 -> 대상" 짝 하나(link·redirect 세그먼트, 링크 쿼리, 아일랜드 props·emit)
package stml

// Binding is one "<from> -> <to>" (or "<to> <- <from>") pair of a mapping
// attribute: data-link-params, data-redirect-params, data-link-query,
// data-props, data-emit. To.Name is "" in the elided form "item.id" that
// data-link-params and data-redirect-params allow.
type Binding struct {
	From Source
	To   Ref
}
