//ff:func feature=stml type=util control=iteration dimension=1
//ff:what kindList — 허용된 원천 종류를 사람이 읽는 꼴로 나열한다
package stml

import "strings"

// kindList renders source kinds the way they are written.
func kindList(kinds []SourceKind) string {
	var parts []string
	for _, k := range kinds {
		parts = append(parts, sourceForms[k])
	}
	return strings.Join(parts, ", ")
}
