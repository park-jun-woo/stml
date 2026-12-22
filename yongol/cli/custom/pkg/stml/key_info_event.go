//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what keyInfo.event — 이벤트 키인지(쓰는 곳이 있고 모두 컴포넌트)
package stml

// event reports whether k is an event key: written, and only by
// components.
func (k *keyInfo) event() bool {
	for _, w := range k.Writers {
		if w.El.Kind != KindComponent {
			return false
		}
	}
	return len(k.Writers) > 0
}
