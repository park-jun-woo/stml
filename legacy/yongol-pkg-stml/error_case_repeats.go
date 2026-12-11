//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what errorCaseRepeats — 오류 경우 하나의 항목 중 이미 본 상태·코드(나머지 담당 포함)를 찾고 seen에 넣는다
package stml

import "fmt"

// errorCaseRepeats returns a finding for every match of ec (and for its
// catch-all) already in seen, and records the rest.
func errorCaseRepeats(ec *ErrorCase, seen map[string]bool) []finding {
	var out []finding
	keys := []string{}
	poss := []ErrorMatch{}
	if ec.CatchAll {
		keys, poss = append(keys, "*"), append(poss, ErrorMatch{Pos: ec.Pos})
	}
	for _, m := range ec.Matches {
		keys, poss = append(keys, fmt.Sprintf("%d:%s", m.Status, m.Code)), append(poss, m)
	}
	for i, k := range keys {
		if seen[k] {
			out = append(out, finding{Pos: poss[i].Pos, Message: fmt.Sprintf("the error case %s is declared twice in this action", errorKeyText(k)), Advice: "Keep one message per status (and code)"})
		}
		seen[k] = true
	}
	return out
}
