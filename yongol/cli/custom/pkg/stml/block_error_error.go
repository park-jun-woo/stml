//ff:func feature=stml type=util control=sequence
//ff:what blockError.Error — 오류 문구
package stml

// Error returns the message.
func (e *blockError) Error() string { return e.msg }
