//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what sitemapReader.attrs — 사이트맵 요소의 속성: 그 요소가 받는 것은 값 꼴을 보고, 다른 사이트맵 요소의 것은 STP-009, 나머지는 foreignAttr
package stml

import "fmt"

// attrs checks the attributes of a sitemap element against allowed, the
// attributes its tag takes.
func (r *sitemapReader) attrs(n *htmlNode, allowed map[string]bool) {
	for _, a := range n.Attrs {
		if allowed[a.Name] {
			r.shape(a)
			continue
		}
		if sitemapVocab[a.Name] || a.Name == "href" || a.Name == "data-layout" || a.Name == "data-access" || a.Name == "data-roles" {
			r.report(a.Pos, CodeStructure, fmt.Sprintf("%s does not go on <%s> in sitemap.html", a.Name, n.Tag), "Block attributes go on <nav data-sitemap>, item attributes on <li>, href on <a>")
			continue
		}
		r.diags = append(r.diags, foreignAttr(a, pageAttrNames, "pages and layouts")...)
	}
}
