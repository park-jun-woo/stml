//ff:func feature=stml type=util control=sequence
//ff:what isKebab — kebab-case 이름(아이콘, variant, size)인가
package stml

// isKebab reports whether v is a kebab-case name (icon, variant, size).
func isKebab(v string) bool {
	return kebabRe.MatchString(v)
}
