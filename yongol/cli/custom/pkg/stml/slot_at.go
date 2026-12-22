//ff:func feature=stml type=rule control=sequence
//ff:what slotAt — 요소 하나가 data-outlet 없는 <slot>인지
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// slotAt reports el when it is a <slot> without data-outlet.
func slotAt(s *scope, el *Element) []finding {
	if !judge(policy.CheckingSTV009, map[string]any{"tag": el.Tag, "kind": kindName(el.Kind)}) {
		return nil
	}
	return []finding{{el.Pos, "<slot> without data-outlet: a layout's only <slot> is its outlet", "Write <slot data-outlet></slot>, or use a skeleton element"}}
}
