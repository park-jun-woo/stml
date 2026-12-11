//ff:func feature=react type=util control=iteration dimension=1
//ff:what propName — prop TS 이름: '-' 뒤 글자를 대문자로, '_'는 그대로(display-name → displayName)
package react

import "strings"

// propName is the TypeScript name of a prop (GRAMMAR §11): a '-' is dropped
// and the next letter upper-cased; '_' stays.
func propName(name string) string {
	parts := strings.Split(name, "-")
	for i := 1; i < len(parts); i++ {
		parts[i] = upperFirst(parts[i])
	}
	return strings.Join(parts, "")
}
