//ff:func feature=stml type=parser control=sequence
//ff:what sitemapReader.shape — 사이트맵 속성 값 꼴을 본다
package stml

// shape reports a sitemap attribute value of the wrong shape.
func (r *sitemapReader) shape(a Attr) {
	if msg := shapeProblem(a); msg != "" {
		r.report(a.ValuePos, CodeValue, msg, "See GRAMMAR.md, sitemap")
	}
}
