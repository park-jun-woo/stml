//ff:func feature=stml type=util control=sequence
//ff:what isTarget — 이동 대상(“/”로 시작하는 고정 경로 또는 페이지 이름)인가
package stml

// isTarget reports whether v is a navigation target: a static path that
// starts with "/" or a page name.
func isTarget(v string) bool {
	return staticRe.MatchString(v) || isPageName(v)
}
