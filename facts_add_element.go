//ff:func feature=stml type=util control=iteration dimension=1
//ff:what facts.addElement — 요소 하나의 읽기(data-in)·쓰기(data-out)를 더하고 fetch하는 op와 그리는 컴포넌트를 기록한다
package stml

// addElement adds the reads and writes of el.
func (f *facts) addElement(s *scope, el *Element) {
	if el.Kind == KindFetch {
		f.Fetched[el.Name] = true
	}
	if el.Kind == KindComponent {
		f.Used[el.Name] = true
	}
	for _, r := range blockRefs(el.In) {
		f.addUse(keyUse{Scope: s, El: el, Ref: r})
	}
	for _, r := range blockRefs(el.Out) {
		f.addUse(keyUse{Scope: s, El: el, Ref: r, Write: true})
	}
}
