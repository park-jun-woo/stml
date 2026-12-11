//ff:func feature=react type=util control=iteration dimension=1
//ff:what orderedNames — 맵 키를 쓴 순서대로, 순서 목록에 없는 키는 이름 순으로 뒤에 붙인다
package react

import (
	"slices"
	"sort"
)

// orderedNames lists the keys of m: those in order first (as written), then
// the rest sorted. Generic over the map value.
func orderedNames[V any](m map[string]V, order []string) []string {
	out := make([]string, 0, len(m))
	for _, name := range order {
		if _, ok := m[name]; ok && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	var rest []string
	for name := range m {
		if !slices.Contains(out, name) {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}
