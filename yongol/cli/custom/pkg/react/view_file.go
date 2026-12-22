//ff:func feature=react type=generator control=sequence
//ff:what view.file — 페이지·레이아웃 .tsx 파일 전체(머리, import, MENU, export function 본문)
package react

import (
	"fmt"
	"strings"
)

// file writes the whole .tsx of the view. menuLayout picks the sitemap
// blocks data-nav shows.
func (v *view) file(menuLayout string) ([]byte, error) {
	if v.root == nil {
		return nil, fmt.Errorf("%s: the file has no root element", v.component)
	}
	hooks, err := v.hooksCode()
	if err != nil {
		return nil, err
	}
	tree, err := v.jsx(v.root, 2)
	if err != nil {
		return nil, err
	}
	fixed := v.fixedHooks()
	var b strings.Builder
	b.WriteString(generatedHeader)
	b.WriteString(v.imp.render())
	if v.useMenu {
		b.WriteString("\nconst MENU: MenuSource[] = " + menuSource(v.in.Site, menuLayout) + ";\n")
	}
	b.WriteString("\nexport function " + v.component + "() {\n")
	b.WriteString(fixed)
	b.WriteString(strings.Join(v.fixedInit, ""))
	b.WriteString(hooks)
	b.WriteString(strings.Join(v.logouts, ""))
	b.WriteString("  return (\n" + tree + "  );\n}\n")
	return []byte(b.String()), nil
}
