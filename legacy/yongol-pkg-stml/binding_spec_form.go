//ff:func feature=stml type=util control=sequence
//ff:what bindingSpec.form — 짝 항목을 어떻게 쓰는지 보여 주는 글자
package stml

// form shows how one item of the attribute is written.
func (s bindingSpec) form() string {
	if s.arrow == "<-" {
		return `"<to> <- <source>"`
	}
	return `"<source> -> <to>"`
}
