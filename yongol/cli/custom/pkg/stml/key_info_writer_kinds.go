//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what keyInfo.writerKinds — 키를 쓰는 요소의 종류를 모은다
package stml

func (k *keyInfo) writerKinds() []string {
	kinds := make([]string, 0, len(k.Writers))
	for _, w := range k.Writers {
		kinds = append(kinds, kindName(w.El.Kind))
	}
	return kinds
}
