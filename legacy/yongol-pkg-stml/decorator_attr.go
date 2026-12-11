//ff:func feature=stml type=parser control=selection
//ff:what decorator.attr — 속성 하나를 HTML 속성, data-param-*, 어휘, 모르는 data-*, 허용 안 된 속성으로 나눠 처리한다
package stml

import (
	"fmt"
	"strings"
)

// attr reads one attribute of el. Nothing is skipped silently: an
// attribute STML does not read, or does not read in this kind of file, is
// a diagnostic.
func (d *decorator) attr(el *Element, a Attr) {
	v, known := vocabulary[a.Name]
	switch {
	case htmlAttrs["*"][a.Name] || htmlAttrs[el.Tag][a.Name]:
		d.htmlValue(el, a)
	case strings.HasPrefix(a.Name, "data-param-") && d.kind == kindPage:
		readParam(d, el, a)
	case known && strings.Contains(v.kinds, d.kind):
		v.read(d, el, a)
	case known || strings.HasPrefix(a.Name, "data-param-"):
		d.report(a.Pos, CodeFileKind, fmt.Sprintf("%s is not read in a %s file", a.Name, d.kind), "Move it to a page, or remove it (RULES.md \"어휘\")")
	case strings.HasPrefix(a.Name, "data-"):
		d.report(a.Pos, CodeUnknownData, fmt.Sprintf("%s is not STML vocabulary", a.Name), "Check the spelling against RULES.md \"어휘\"")
	default:
		d.report(a.Pos, CodeHTMLAttr, fmt.Sprintf("%s is not allowed on <%s>", a.Name, el.Tag), htmlAttrAdvice(a.Name))
	}
}
