//ff:func feature=stml type=rule control=selection
//ff:what eventReaderProblem — 이벤트 키를 읽는 요소가 action 하나가 아니면 진단한다
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// eventReaderProblem reports an event key read by no element, by more
// than one, or by an element that is not an action.
func eventReaderProblem(k *keyInfo) []finding {
	readers := k.readerElements()
	reader := ""
	if len(readers) > 0 {
		reader = kindName(readers[0].Kind)
	}
	if !judge(policy.CheckingSTV048, map[string]any{
		"event":   k.event(),
		"readers": len(readers),
		"reader":  reader,
	}) {
		return nil
	}
	advice := "An event key is read by exactly one data-action, which it runs"
	switch {
	case len(readers) == 0:
		return []finding{{k.Writers[0].Ref.Pos, fmt.Sprintf("event key ctx[%q] is read by nothing", k.Name), advice}}
	case len(readers) > 1:
		return []finding{{readers[1].Pos, fmt.Sprintf("event key ctx[%q] is read by %d elements", k.Name, len(readers)), advice}}
	default:
		return []finding{{k.Readers[0].Ref.Pos, fmt.Sprintf("event key ctx[%q] is read by <%s>, which is not a data-action", k.Name, readers[0].Tag), advice + "; pass values between components through a response key or ctx[\"query\"]"}}
	}
}
