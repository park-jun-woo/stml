//ff:func feature=stml type=util control=iteration dimension=1
//ff:what reachedPages — 뿌리에서 간선을 따라 닿는 페이지 집합(너비 우선)
package stml

// reachedPages returns the pages reachable from roots along edges.
func reachedPages(roots []*Page, edges map[*Page][]*Page) map[*Page]bool {
	seen := map[*Page]bool{}
	queue := append([]*Page(nil), roots...)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if seen[p] {
			continue
		}
		seen[p] = true
		queue = append(queue, edges[p]...)
	}
	return seen
}
