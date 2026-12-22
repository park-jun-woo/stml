//ff:func feature=react type=util control=iteration dimension=1
//ff:what outWrites — out 블록의 쓰기 목록(결과 이름 → ctx 참조). 맨 참조 꼴은 이름 ""
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// outWrites lists the writes of an out block as (result name, ref) pairs;
// the bare-reference form has the name "" (the whole response body).
func outWrites(b *stml.Block) []stml.Entry {
	if b == nil {
		return nil
	}
	if b.Whole != nil {
		return []stml.Entry{{Value: stml.Value{Kind: stml.ValueRef, Ref: b.Whole}}}
	}
	var out []stml.Entry
	for _, e := range b.Entries {
		if e.Value.Kind == stml.ValueRef && e.Value.Ref != nil {
			out = append(out, e)
		}
	}
	return out
}
