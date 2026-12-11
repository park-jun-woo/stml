//ff:func feature=stml type=parser control=selection
//ff:what decorator.foreign — 사이트맵 요소가 읽지 않는 속성을 종류별로 진단한다
package stml

import (
	"fmt"
	"strings"
)

// foreign reports an attribute a sitemap element does not read: page
// vocabulary (STP-006), an unknown data-* (STP-005) or another HTML
// attribute (STP-004).
func (d *decorator) foreign(tag string, a Attr) {
	_, page := vocabulary[a.Name]
	switch {
	case page || sitemapNames[a.Name]:
		d.report(a.Pos, CodeFileKind, fmt.Sprintf("%s is not read on a sitemap <%s>", a.Name, tag), "See RULES.md \"사이트맵\" for where each attribute goes")
	case strings.HasPrefix(a.Name, "data-"):
		d.report(a.Pos, CodeUnknownData, fmt.Sprintf("%s is not STML vocabulary", a.Name), "Check the spelling against RULES.md \"사이트맵\"")
	default:
		d.report(a.Pos, CodeHTMLAttr, fmt.Sprintf("%s is not allowed on a sitemap <%s>", a.Name, tag), htmlAttrAdvice(a.Name))
	}
}
