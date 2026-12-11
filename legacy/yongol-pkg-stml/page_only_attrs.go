//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what pageOnlyAttrs — 페이지 아닌 사이트맵 항목에 붙은 페이지 전용 속성
package stml

import (
	"fmt"
	"slices"
)

// pageOnlyItemAttrs mean something only on a page entry.
var pageOnlyItemAttrs = []string{"data-crumb-field", "data-index", "data-menu"}

// pageOnlyAttrs reports page-only attributes on an entry without
// data-page.
func pageOnlyAttrs(it *SitemapItem) []finding {
	var out []finding
	for _, a := range it.Attrs {
		if slices.Contains(pageOnlyItemAttrs, a.Name) {
			out = append(out, finding{Pos: a.Pos, Message: fmt.Sprintf("%s on an entry without data-page", a.Name), Advice: "Move it to a page entry"})
		}
	}
	return out
}
