//ff:func feature=stml type=parser control=selection
//ff:what sitemapReader.misplaced — 사이트맵 나무의 제자리가 아닌 내용 한 칸을 진단한다(사이트맵 요소가 아니면 STP-003, 자리가 틀리면 STP-009)
package stml

import "fmt"

// misplaced reports k where the sitemap tree does not take it; where says
// what the enclosing element holds ("" when nothing is misplaced there by
// construction).
func (r *sitemapReader) misplaced(k htmlKid, where string) {
	switch {
	case k.Node == nil:
		r.report(k.Pos, CodeStructure, fmt.Sprintf("text %q: %s", k.Text, where), "Labels are written inside <li>")
	case !sitemapTags[k.Node.Tag]:
		r.report(k.Pos, CodeTag, fmt.Sprintf("<%s> is not a sitemap.html element", k.Node.Tag), "sitemap.html uses nav, ul, li and a")
	default:
		r.report(k.Pos, CodeStructure, fmt.Sprintf("<%s> is out of place: %s", k.Node.Tag, where), "Write <nav data-sitemap><ul><li>...</li></ul></nav>")
	}
}
