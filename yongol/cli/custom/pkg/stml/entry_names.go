//ff:func feature=stml type=util control=iteration dimension=1
//ff:what entryNames — 입력 블록의 항목 이름을 모은다
package stml

func entryNames(b *Block) []string {
	if b == nil {
		return nil
	}
	names := make([]string, 0, len(b.Entries))
	for _, e := range b.Entries {
		names = append(names, e.Name)
	}
	return names
}
