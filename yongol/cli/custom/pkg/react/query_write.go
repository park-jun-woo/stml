//ff:func feature=react type=generator control=sequence
//ff:what view.queryWrite — 이벤트의 query 쓰기 콜백 식(스칼라 이벤트면 String(v), 나머지는 v를 withQuery가 JSON으로)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// queryWrite writes the callback of an event that sets ctx["query"][name].
func (v *view) queryWrite(el *stml.Element, event, name string) string {
	v.useSetSearch = true
	v.imp.add("../stml/runtime", "withQuery")
	value := "v"
	if c := v.in.Site.Components[el.Name]; c != nil && isScalarSchema(c.Events[event]) {
		value = "String(v)"
	}
	return "(v) => setSearchParams((prev) => withQuery(prev, " + jsString(name) + ", " + value + "))"
}
