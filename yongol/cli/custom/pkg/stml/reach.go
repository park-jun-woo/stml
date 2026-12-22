//ff:func feature=stml type=util control=iteration dimension=1
//ff:what reach — 그래프에서 키 하나로부터 닿는 키들(자기 자신은 고리가 있을 때만)
package stml

// reach adds to seen every key reachable from key in one or more steps.
func reach(g map[string][]string, key string, seen map[string]bool) map[string]bool {
	for _, next := range g[key] {
		if !seen[next] {
			seen[next] = true
			reach(g, next, seen)
		}
	}
	return seen
}
