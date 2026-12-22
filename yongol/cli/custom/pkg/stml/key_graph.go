//ff:func feature=stml type=util control=iteration dimension=1
//ff:what keyGraph — 키 그래프: 요소가 읽는 키 → 그 요소가 쓰는 키(예약 키·이벤트 키 빼고)
package stml

// keyGraph returns the edges read key -> written key of the elements of
// s. Reserved keys and event keys are left out: a user event breaks the
// chain.
func keyGraph(s *scope) map[string][]string {
	g := map[string][]string{}
	for _, el := range s.Elements {
		addEdges(g, chainKeys(s, el.In), chainKeys(s, el.Out))
	}
	return g
}
