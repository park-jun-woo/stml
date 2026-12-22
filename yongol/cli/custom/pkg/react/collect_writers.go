//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.collectWriters — 예약 키가 아닌 키마다 쓰는 요소를 찾는다(fetch·action → 응답 키, 컴포넌트 → 이벤트 키)
package react

// collectWriters records who writes each non-reserved key. The first writer
// wins; a key written twice is a Check error, not the generator's concern.
func (v *view) collectWriters() {
	for _, el := range v.elements {
		for _, w := range outWrites(el.Out) {
			v.recordWriter(el, w)
		}
	}
}
