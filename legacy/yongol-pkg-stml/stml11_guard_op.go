//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml11GuardOp — 조건식의 <Op>.x·<Op>.lifecycle 참조가 이 페이지의 data-fetch인가
package stml

import "fmt"

// stml11GuardOp reports a condition referring to an operation that is not
// a data-fetch of the same page (<Op>.<field>, <Op>.loading): there is no
// such result on the screen.
func stml11GuardOp(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		ops := pageFetchOps(p)
		for _, s := range pageSources(p) {
			if s.Kind == SourceOp && !ops[s.Op] {
				out = append(out, finding{Pos: s.Pos, Message: fmt.Sprintf("%s is not a data-fetch of this page", s.Op), Advice: "Refer to a fetch on this page, or to a response field in scope"})
			}
		}
	}
	return out
}
