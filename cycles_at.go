//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what cyclesAt — 범위 하나의 키 그래프에서 고리(강한 연결 요소)마다 한 번 진단한다
package stml

// cyclesAt reports each cycle of the key graph of s once.
func cyclesAt(s *scope) []finding {
	g := keyGraph(s)
	var out []finding
	for _, name := range s.Order {
		out = append(out, cycleAt(s, g, name)...)
	}
	return out
}
