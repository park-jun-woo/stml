//ff:func feature=stml type=util control=iteration dimension=1
//ff:what hasEntry — 블록에 이름이 같은 항목이 있는지
package stml

// hasEntry reports whether block b has an entry named name.
func hasEntry(b *Block, name string) bool {
	if b == nil {
		return false
	}
	for _, e := range b.Entries {
		if e.Name == name {
			return true
		}
	}
	return false
}
