//ff:func feature=stml type=parser control=sequence
//ff:what readOutcome — data-outcome 값("*" 또는 응답 조건식)을 읽는다
package stml

// readOutcome reads data-outcome: "*" for the default branch, otherwise a
// condition on the 2xx response.
func readOutcome(d *decorator, el *Element, a Attr) {
	if a.Value == "*" {
		el.Outcome = &Outcome{Default: true}
		return
	}
	el.Outcome = &Outcome{When: d.guard(a)}
}
