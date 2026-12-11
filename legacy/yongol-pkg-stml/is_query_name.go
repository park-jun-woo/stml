//ff:func feature=stml type=util control=sequence
//ff:what isQueryName — URL 쿼리 파라미터 이름 꼴인가
package stml

// isQueryName reports whether v is a URL query parameter name.
func isQueryName(v string) bool {
	return queryNameRe.MatchString(v)
}
