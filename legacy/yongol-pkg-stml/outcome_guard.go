//ff:func feature=stml type=util control=sequence
//ff:what outcomeGuard — 요소의 data-outcome 조건식(없거나 "*"면 nil)
package stml

// outcomeGuard returns the condition of el's data-outcome, or nil.
func outcomeGuard(el *Element) *Guard {
	if el.Outcome == nil {
		return nil
	}
	return el.Outcome.When
}
