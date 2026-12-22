//ff:func feature=react type=util control=sequence
//ff:what tsKey — 객체 키를 TS로: 식별자면 그대로, 아니면 따옴표
package react

// tsKey writes an object key: bare when it is an identifier, quoted otherwise.
func tsKey(name string) string {
	if isIdent(name) {
		return name
	}
	return jsString(name)
}
