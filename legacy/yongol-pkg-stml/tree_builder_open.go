//ff:func feature=stml type=parser control=sequence
//ff:what treeBuilder.open — 시작 태그로 요소를 만들어 붙이고, 빈 요소가 아니면 연다
package stml

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// open adds the element of a start tag. A void element (input, img, br,
// hr) and a self-closing tag ("<x/>") are complete; any other element
// stays open until its end tag.
func (b *treeBuilder) open(tag string, raw []byte, off int, selfClosing bool) {
	el := &Element{Tag: tag, Pos: b.pos(off)}
	el.Attrs = b.attrs(raw, off)
	if !allowedTags[tag] {
		b.report(el.Pos, diagnostic.LevelCheck, CodeTag, fmt.Sprintf("<%s> is not an STML element", tag), "Use an HTML5 semantic element (see RULES.md \"허용 요소\")")
	}
	b.append(Child{Element: el, Pos: el.Pos})
	if selfClosing || voidTags[tag] {
		return
	}
	b.stack = append(b.stack, el)
}
