//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what facts.bodyEventAt — action의 맨 data-in이 가리키는 이벤트가 계약에서 object(또는 $ref)가 아니면 진단한다(STV-049)
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// bodyEventAt reports an action whose bare data-in names an event that
// the writing component's contract declares as neither type: object nor a
// $ref: a bare data-in is the request body (or, for an op without a body,
// only the trigger), so its value is an object. Components without a
// contract are reported by STV-052.
func (f *facts) bodyEventAt(s *scope, el *Element) []finding {
	if el.In == nil || el.In.Whole == nil || !s.isEvent(el.In.Whole.Path[0]) {
		return nil
	}
	var out []finding
	for _, w := range s.Keys[el.In.Whole.Path[0]].Writers {
		name, schema := writtenEvent(contractOf(f.Site, w.El), w)
		if schema != nil && judge(policy.CheckingSTV049, map[string]any{
			"kind": kindName(el.Kind),
			"type": schema.Type,
			"ref":  schema.Ref,
		}) {
			out = append(out, finding{el.In.Whole.Pos, fmt.Sprintf("bare data-in %s is event %s of %s, which is type %s: a bare data-in sends an object", refText(el.In.Whole), name, w.El.Name, schema.Type), fmt.Sprintf("Make event %s type: object (or a $ref) in components/%s.yaml, or name the fields: data-in='{name: ctx[\"key\"]}'", name, w.El.Name)})
		}
	}
	return out
}
