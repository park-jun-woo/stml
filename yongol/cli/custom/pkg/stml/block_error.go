//ff:type feature=stml type=model
//ff:what blockError — 블록의 첫 문법 오류(값 안 바이트 위치와 문구)
package stml

// blockError is the first syntax error of a block: a block is read up to
// its first error, which is reported alone.
type blockError struct {
	off int // byte offset into the value
	msg string
}
