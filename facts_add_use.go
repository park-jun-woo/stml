//ff:func feature=stml type=util control=sequence
//ff:what facts.addUse — ctx 쓰임 하나를 더한다(예약 키가 아니면 키의 쓰는 곳·읽는 곳에도)
package stml

// addUse records u, and for a non-reserved key its writer or reader.
func (f *facts) addUse(u keyUse) {
	f.Uses = append(f.Uses, u)
	if reservedKeys[u.Ref.Path[0]] {
		return
	}
	k := u.Scope.key(u.Ref.Path[0])
	if u.Write {
		k.Writers = append(k.Writers, u)
		return
	}
	k.Readers = append(k.Readers, u)
}
