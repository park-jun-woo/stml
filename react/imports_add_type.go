//ff:func feature=react type=util control=sequence
//ff:what imports.addType — 형 전용 import 하나를 더한다(값으로 이미 있으면 그대로)
package react

// addType records a type-only import of name from mod.
func (im *imports) addType(mod, name string) {
	im.put(mod, name, true)
}
