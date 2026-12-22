//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what elementKind — 요소 종류와 이름: 처음 나온 data-fetch·data-action·data-component, 아니면 <slot data-outlet>, 아니면 뼈대
package stml

import (
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// elementKind decides what an element does: the first of data-fetch,
// data-action and data-component in written order (a second is reported
// by Check), else outlet for <slot data-outlet>, else a skeleton element.
func elementKind(tag string, attrs []Attr) (Kind, string, diagnostic.Pos) {
	for _, a := range attrs {
		if k, ok := markerKinds[a.Name]; ok {
			return k, a.Value, a.ValuePos
		}
	}
	if tag == "slot" && slices.ContainsFunc(attrs, func(a Attr) bool { return a.Name == "data-outlet" }) {
		return KindOutlet, "", diagnostic.Pos{}
	}
	return KindLayout, "", diagnostic.Pos{}
}
