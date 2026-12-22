//ff:func feature=react type=generator control=iteration dimension=1
//ff:what newView — 페이지·레이아웃 하나의 view를 만들고 키 쓰는 요소·이벤트 계기를 모은다. 예약어와도 겹치지 않게 이름을 받는다
package react

import (
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// newView prepares one page or layout for generation.
func newView(in *Input, component string, layout bool, root *stml.Element, elements []*stml.Element) *view {
	v := &view{
		in:        in,
		component: component,
		layout:    layout,
		root:      root,
		elements:  elements,
		responses: map[string]*stml.Element{},
		events:    map[string]eventSource{},
		actionOf:  map[string]*stml.Element{},
		triggerOf: map[*stml.Element]string{},
		hookVar:   map[*stml.Element]string{},
		slotVar:   map[string]string{},
		fixedVar:  map[string]string{},
		logoutVar: map[string]string{},
		names:     newNamer(append(slices.Clone(fixedNames), tsReservedWords...)...),
		imp:       &imports{},
	}
	v.names.take(component)
	for _, el := range elements {
		if el.Kind == stml.KindComponent {
			v.names.taken[pascal(el.Name)] = true
			v.names.taken[pascal(el.Name)+"Props"] = true
		}
	}
	v.collectWriters()
	v.collectTriggers()
	return v
}
