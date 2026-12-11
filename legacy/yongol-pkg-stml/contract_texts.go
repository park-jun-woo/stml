//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what contractTexts — 요소의 직접 글자마다 계약 전용 페이지 진단
package stml

// contractTexts returns a finding for every direct text run of el.
func contractTexts(el *Element) []finding {
	var out []finding
	for _, c := range el.Children {
		if c.Element == nil {
			out = append(out, finding{Pos: c.Pos, Message: "text on a contract-only page is not generated and is ignored", Advice: "Leave the element empty: the contract page declares ops, params, fields, results and errors only"})
		}
	}
	return out
}
