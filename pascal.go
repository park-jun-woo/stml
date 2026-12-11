//ff:func feature=contract type=util control=iteration dimension=1
//ff:what pascal — kebab 이름을 PascalCase로(post-view → PostView)
package stml

import "strings"

// pascal turns a kebab-case name into PascalCase.
func pascal(name string) string {
	parts := strings.Split(name, "-")
	for i, p := range parts {
		parts[i] = strings.ToUpper(p[:min(1, len(p))]) + p[min(1, len(p)):]
	}
	return strings.Join(parts, "")
}
