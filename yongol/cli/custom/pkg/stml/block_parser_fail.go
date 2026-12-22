//ff:func feature=stml type=util control=sequence
//ff:what blockParser.fail — 값 안 위치 off의 문법 오류를 만든다
package stml

import "fmt"

// fail returns the syntax error at byte off of the value.
func (p *blockParser) fail(off int, format string, args ...any) error {
	return &blockError{off: off, msg: fmt.Sprintf(format, args...)}
}
