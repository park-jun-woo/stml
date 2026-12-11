//ff:func feature=stml type=util control=sequence
//ff:what isIdent — 점 없는 필드·속성 이름인가
package stml

// isIdent reports whether v is one field or prop name.
func isIdent(v string) bool {
	return identRe.MatchString(v)
}
