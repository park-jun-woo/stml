//ff:type feature=stml type=model
//ff:what guardToken — 조건식 토큰 하나(종류, 글자, 값 안 바이트 위치)
package stml

// guardToken is one token of a guard with its byte offset in the value.
type guardToken struct {
	kind guardTokKind
	text string
	off  int
}
