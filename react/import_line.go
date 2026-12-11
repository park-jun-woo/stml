//ff:func feature=react type=generator control=iteration dimension=1
//ff:what importLine — 모듈 하나의 import 줄(이름 순, 모두 형 전용이면 import type)
package react

import (
	"sort"
	"strings"
)

// importLine writes one "import { ... } from 'mod';" line.
func importLine(mod string, names map[string]bool) string {
	sorted := make([]string, 0, len(names))
	allTypes := true
	for name, typeOnly := range names {
		sorted = append(sorted, name)
		allTypes = allTypes && typeOnly
	}
	sort.Strings(sorted)
	parts := make([]string, len(sorted))
	for i, name := range sorted {
		parts[i] = name
		if names[name] && !allTypes {
			parts[i] = "type " + name
		}
	}
	keyword := "import"
	if allTypes {
		keyword = "import type"
	}
	return keyword + " { " + strings.Join(parts, ", ") + " } from '" + mod + "';\n"
}
