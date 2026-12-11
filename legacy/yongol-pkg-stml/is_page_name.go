//ff:func feature=stml type=util control=sequence
//ff:what isPageName — 페이지·레이아웃 이름(파일 이름에서 .html을 뺀 것) 꼴인가
package stml

// isPageName reports whether v is a page or layout name: a file name
// without .html, lower-case.
func isPageName(v string) bool {
	return pageNameRe.MatchString(v)
}
