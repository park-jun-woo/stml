//ff:func feature=stml type=util control=iteration dimension=1
//ff:what refNames — Ref 목록의 이름을 정렬해 한 줄로
package stml

import (
	"slices"
	"strings"
)

// refNames returns the names of refs, sorted and space-joined.
func refNames(refs []Ref) string {
	var names []string
	for _, r := range refs {
		names = append(names, r.Name)
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}
