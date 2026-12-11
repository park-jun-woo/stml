//ff:func feature=react type=util control=iteration dimension=1
//ff:what newNamer — 미리 쓰는 이름(훅·런타임 함수·컴포넌트)을 잡아 둔 namer를 만든다
package react

// newNamer returns a namer with the given names already taken.
func newNamer(fixed ...string) *namer {
	n := &namer{taken: map[string]bool{}}
	for _, name := range fixed {
		n.taken[name] = true
	}
	return n
}
