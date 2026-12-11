//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.checkTag — 페이지·레이아웃 요소가 뼈대 요소(레이아웃은 slot도)인지 본다
package stml

import "fmt"

// checkTag reports an element that is not a skeleton element. <slot> is
// read in layouts only.
func (r *fileReader) checkTag(n *htmlNode) {
	if skeletonTags[n.Tag] || (r.layout && n.Tag == "slot") {
		return
	}
	advice := "Use a skeleton element (main, section, article, aside, header, footer, nav, form, div, search, dialog, ul, li) or draw it with a component (data-component)"
	if n.Tag == "slot" {
		advice = "<slot data-outlet> belongs in a layout (layouts/<name>.html)"
	}
	r.report(n.Pos, CodeTag, fmt.Sprintf("<%s> is not an STML element here", n.Tag), advice)
}
