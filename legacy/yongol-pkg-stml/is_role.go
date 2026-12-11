//ff:func feature=stml type=util control=sequence
//ff:what isRole — 역할 이름 꼴인가
package stml

// isRole reports whether v has the shape of a role name.
func isRole(v string) bool {
	return roleRe.MatchString(v)
}
