//ff:func feature=stml type=util control=sequence
//ff:what guardError.Error — 오류 문구(위치는 진단의 Pos로 간다)
package stml

// Error returns the message; the offset goes to the diagnostic's Pos.
func (e *guardError) Error() string {
	return e.msg
}
