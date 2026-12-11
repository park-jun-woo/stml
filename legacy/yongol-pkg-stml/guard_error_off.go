//ff:func feature=stml type=util control=sequence
//ff:what guardErrorOff — 조건식 오류의 값 안 바이트 위치(guardError가 아니면 0, 값 첫머리)
package stml

import "errors"

// guardErrorOff returns the byte offset in the value that err points at:
// the offset of a *guardError in its chain, else 0 (the value start).
func guardErrorOff(err error) int {
	var ge *guardError
	if errors.As(err, &ge) {
		return ge.off
	}
	return 0
}
