//ff:func feature=react type=util control=selection
//ff:what imports.put — import 하나를 기록한다. 값 import가 형 전용보다 이긴다
package react

// put records name from mod; a value import wins over a type-only one.
func (im *imports) put(mod, name string, typeOnly bool) {
	if im.mods == nil {
		im.mods = map[string]map[string]bool{}
	}
	if im.mods[mod] == nil {
		im.mods[mod] = map[string]bool{}
	}
	old, seen := im.mods[mod][name]
	im.mods[mod][name] = typeOnly && (!seen || old)
}
