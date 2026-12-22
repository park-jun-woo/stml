//ff:func feature=stml type=rule control=sequence
//ff:what actionTriggerAt — action 하나가 읽는 이벤트 키 수와 맨 data-in을 본다
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// actionTriggerAt reports an action that reads no event key or more than
// one (the event key is what runs it), and a bare data-in that is no
// event key.
func actionTriggerAt(s *scope, el *Element) []finding {
	var out []finding
	if el.In != nil && el.In.Whole != nil && judge(policy.CheckingSTV049, map[string]any{"kind": kindName(el.Kind), "event": s.isEvent(el.In.Whole.Path[0])}) {
		out = append(out, finding{el.In.Whole.Pos, fmt.Sprintf("bare data-in %s is not an event key: a bare data-in sends a component event as the request body", refText(el.In.Whole)), "Name the fields: data-in='{name: ctx[\"key\"]}'"})
	}
	if keys := eventKeysRead(s, el); judge(policy.CheckingSTV049, map[string]any{"kind": kindName(el.Kind), "count": len(keys)}) {
		out = append(out, finding{el.NamePos, fmt.Sprintf("action %s reads %d event keys: it reads exactly one, the component event that runs it", el.Name, len(keys)), "Read the event of the form or button component in data-in, e.g. data-in='ctx[\"submit\"]'"})
	}
	return out
}
