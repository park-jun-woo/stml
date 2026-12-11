//ff:func feature=stml type=util control=selection
//ff:what htmlAttrAdvice — 읽지 않는 HTML 속성을 어디로 옮길지 알려 주는 조언
package stml

import "strings"

// htmlAttrAdvice says where the decision an HTML attribute tried to make
// belongs.
func htmlAttrAdvice(name string) string {
	switch {
	case name == "style":
		return `Look is decided in style.css: name a component class of its @layer components with class="..."`
	case name == "href":
		return "Links are data-link on a component (the generator passes links), or <a href> in sitemap.html"
	case name == "id" || name == "for" || strings.HasPrefix(name, "aria-") || strings.HasPrefix(name, "on"):
		return "DOM wiring and event handlers are implementation: they belong to a component's .tsx"
	}
	return "Remove it; see GRAMMAR.md, attribute table, for what STML reads"
}
