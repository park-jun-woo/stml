//ff:type feature=stml type=model
//ff:what host — 속성이 놓일 수 있는 요소 조건과 그 설명
package stml

// host is where an attribute may sit: a predicate on the element carrying
// it and the words for the message.
type host struct {
	ok   func(*Element) bool
	what string
}
