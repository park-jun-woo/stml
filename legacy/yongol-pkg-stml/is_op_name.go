//ff:func feature=stml type=util control=sequence
//ff:what isOpName — PascalCase 이름(operationId, 컴포넌트 이름)인가
package stml

// isOpName reports whether v is a PascalCase name: an operationId or a
// component name.
func isOpName(v string) bool {
	return opNameRe.MatchString(v)
}
