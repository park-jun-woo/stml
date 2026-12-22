//ff:func feature=react type=generator control=iteration dimension=1
//ff:what publicOps — 인증 없이 부르는 op들의 "METHOD /path" 목록(정렬)
package react

import (
	"sort"
	"strings"
)

// publicOps lists "METHOD /path" of every public op, sorted.
func publicOps(ops map[string]Op) []string {
	var out []string
	for _, op := range ops {
		if op.Public {
			out = append(out, strings.ToUpper(op.Method)+" "+op.Path)
		}
	}
	sort.Strings(out)
	return out
}
