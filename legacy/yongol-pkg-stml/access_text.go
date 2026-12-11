//ff:func feature=stml type=util control=sequence
//ff:what accessText — 접근 선언을 적힌 꼴로("pending:mfa")
package stml

// accessText renders an access the way it is written.
func accessText(a *Access) string {
	if a.Purpose == "" {
		return a.Kind
	}
	return a.Kind + ":" + a.Purpose
}
