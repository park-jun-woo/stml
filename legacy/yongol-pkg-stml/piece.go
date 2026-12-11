//ff:type feature=stml type=model
//ff:what piece — 속성 값을 나눈 조각 하나(공백을 뺀 글자와 값 안 바이트 위치)
package stml

// piece is one trimmed part of a split attribute value and the byte offset
// where it starts in the value.
type piece struct {
	text string
	off  int
}
