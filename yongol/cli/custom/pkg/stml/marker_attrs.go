//ff:func feature=stml type=util control=iteration dimension=1
//ff:what markerAttrs — 요소의 종류 표시 속성들(data-fetch·data-action·data-component), 쓴 차례
package stml

// markerAttrs returns the kind markers of el in written order.
func markerAttrs(el *Element) []Attr {
	var out []Attr
	for _, a := range el.Attrs {
		if _, ok := markerKinds[a.Name]; ok {
			out = append(out, a)
		}
	}
	return out
}
