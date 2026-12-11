//ff:type feature=stml type=model
//ff:what guardError — 조건식 문법 오류(문구와 값 안 바이트 위치)
package stml

// guardError is a syntax error of a guard: what is wrong and the byte
// offset in the attribute value where it is, so the diagnostic points at
// the spot instead of the start of the value.
type guardError struct {
	off int
	msg string
}
