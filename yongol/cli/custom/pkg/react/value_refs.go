//ff:func feature=react type=util control=selection
//ff:what valueRefs — 값 하나(참조, 객체, 배열) 속 ctx 참조를 out에 덧붙인다
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// valueRefs appends the ctx references inside v to out.
func valueRefs(v stml.Value, out []*stml.CtxRef) []*stml.CtxRef {
	switch v.Kind {
	case stml.ValueRef:
		return append(out, v.Ref)
	case stml.ValueObject:
		for _, e := range v.Object {
			out = valueRefs(e.Value, out)
		}
	case stml.ValueArray:
		for _, item := range v.Array {
			out = valueRefs(item, out)
		}
	}
	return out
}
