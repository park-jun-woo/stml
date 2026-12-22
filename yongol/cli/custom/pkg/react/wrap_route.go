//ff:func feature=react type=util control=sequence
//ff:what wrapRoute — 경로 없는 부모 라우트({ element, children: [...] })로 감싼다
package react

import "strings"

// wrapRoute writes "{ element: <el>, children: [ inner ] }," at depth.
func wrapRoute(element, inner string, depth int) string {
	pad := strings.Repeat("  ", depth)
	return pad + "{\n" + pad + "  element: " + element + ",\n" + pad + "  children: [\n" + inner + pad + "  ],\n" + pad + "},\n"
}
