//ff:func feature=stml type=util control=sequence
//ff:what isFieldPath — 점으로 이은 필드 경로인가
package stml

// isFieldPath reports whether v is a dotted field path ("owner.name").
func isFieldPath(v string) bool {
	return fieldPathRe.MatchString(v)
}
