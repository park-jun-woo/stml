//ff:func feature=stml type=util control=iteration dimension=1
//ff:what kebabToCamel — kebab-case를 camelCase로(레거시 data-param-* 이름 규칙)
package stml

import "strings"

// kebabToCamel converts "gallery-id" to "galleryId", the legacy rule for
// data-param-* names (HTML lower-cases attribute names, so the suffix cannot
// carry case).
func kebabToCamel(s string) string {
	parts := strings.Split(s, "-")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}
