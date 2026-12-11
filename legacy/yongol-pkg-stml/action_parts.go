//ff:func feature=stml type=util control=sequence
//ff:what actionParts — data-action 요소 안의(자신 포함) 요소들, 안쪽 다른 action 아래는 뺀다
package stml

// actionParts returns the elements of the action element act that belong
// to it: itself and everything below, except below a nested data-action
// (STV-005 reports that one).
func actionParts(act *Element) []*Element {
	var out []*Element
	walkElements([]*Element{act}, nil, func(e *Element, anc []*Element) {
		if !hasAncestor(anc[min(1, len(anc)):], func(a *Element) bool { return a.Action != nil }) {
			out = append(out, e)
		}
	})
	return out
}
