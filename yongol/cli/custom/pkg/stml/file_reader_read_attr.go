//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readAttr — 속성 하나: 어휘에 있으면 값 꼴을 보고 읽고, 없으면 왜 안 되는지 진단한다
package stml

// readAttr reads one attribute of a page or layout element: a vocabulary
// attribute has its value shape checked and is read into el; anything
// else is reported by foreignAttr.
func (r *fileReader) readAttr(el *Element, a Attr) {
	read, ok := pageVocab[a.Name]
	if !ok {
		r.diags = append(r.diags, foreignAttr(a, sitemapVocab, "sitemap.html")...)
		return
	}
	if msg := shapeProblem(a); msg != "" {
		r.report(a.ValuePos, CodeValue, msg, "See GRAMMAR.md, attribute table")
	}
	read(r, el, a)
}
