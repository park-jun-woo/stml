//ff:func feature=react type=generator control=iteration dimension=1
//ff:what imports.render — import 줄들(모듈 이름 순, 이름 순; 모두 형이면 import type)
package react

import (
	"sort"
	"strings"
)

// render writes the import lines, modules and names sorted.
func (im *imports) render() string {
	mods := make([]string, 0, len(im.mods))
	for mod := range im.mods {
		mods = append(mods, mod)
	}
	sort.Strings(mods)
	var b strings.Builder
	for _, mod := range mods {
		b.WriteString(importLine(mod, im.mods[mod]))
	}
	return b.String()
}
