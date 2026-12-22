//ff:func feature=react type=util control=sequence
//ff:what camel — 이름을 camelCase TS 이름으로(signup-form → signupForm, 1st → x1st)
package react

// camel is pascal with a lower-case first letter: a local constant name.
func camel(name string) string {
	return lowerFirst(pascal(name))
}
