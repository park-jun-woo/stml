//ff:func feature=react type=util control=sequence
//ff:what imports.add — 값 import 하나를 더한다(형 전용으로 이미 있으면 값으로 올린다)
package react

// add records a value import of name from mod.
func (im *imports) add(mod, name string) {
	im.put(mod, name, false)
}
