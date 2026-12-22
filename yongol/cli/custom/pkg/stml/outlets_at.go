//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what outletsAt — 레이아웃 하나의 outlet 수: 없으면 뿌리에, 둘째부터는 그 자리에 진단
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// outletsAt reports a layout with no outlet (at its root) and every
// outlet after the first.
func outletsAt(l *Layout) []finding {
	var outlets []*Element
	for _, el := range l.Elements {
		if el.Kind == KindOutlet {
			outlets = append(outlets, el)
		}
	}
	if !judge(policy.CheckingSTV032, map[string]any{"outlets": len(outlets)}) {
		return nil
	}
	if len(outlets) == 0 && l.Root != nil {
		return []finding{{l.Root.Pos, "layout " + l.Name + " has no <slot data-outlet>: the page has nowhere to be drawn", "Write <slot data-outlet></slot> where the page goes"}}
	}
	var out []finding
	for _, el := range outlets[min(1, len(outlets)):] {
		out = append(out, finding{el.Pos, "second <slot data-outlet>: a layout draws its page in one place", "Keep one outlet"})
	}
	return out
}
