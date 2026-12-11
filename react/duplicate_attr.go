//ff:func feature=react type=util control=iteration dimension=1
//ff:what duplicateAttr — JSX 속성들 가운데 이름이 두 번 나온 첫 속성 이름("" = 없음)
package react

import "strings"

// duplicateAttr returns the first attribute name that occurs twice in attrs
// ("name={...}" each), or "".
func duplicateAttr(attrs []string) string {
	seen := map[string]bool{}
	for _, a := range attrs {
		name, _, _ := strings.Cut(a, "=")
		if seen[name] {
			return name
		}
		seen[name] = true
	}
	return ""
}
