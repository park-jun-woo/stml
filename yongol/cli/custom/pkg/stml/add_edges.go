//ff:func feature=stml type=util control=iteration dimension=1
//ff:what addEdges — 읽는 키마다 쓰는 키들로 가는 변을 더한다
package stml

// addEdges adds an edge from every key of ins to every key of outs.
func addEdges(g map[string][]string, ins, outs []string) {
	for _, in := range ins {
		g[in] = append(g[in], outs...)
	}
}
