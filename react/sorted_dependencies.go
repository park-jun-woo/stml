//ff:func feature=react type=util control=iteration dimension=1
//ff:what sortedDependencies — 이름 → 버전 맵을 이름순 의존성 목록으로
package react

import "sort"

// sortedDependencies lists a name -> version map in name order.
func sortedDependencies(m map[string]string) []dependency {
	out := make([]dependency, 0, len(m))
	for name, version := range m {
		out = append(out, dependency{Name: name, Version: version})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
