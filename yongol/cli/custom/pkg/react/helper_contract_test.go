//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what contract — 시험용 계약(props는 이름·형 쌍 순서대로, TSX 경로; 이벤트는 withEvent로)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// contract builds a contract; props are name, type, name, type ... (see
// schemaOf).
func contract(name, tsx string, required []string, props ...string) *stml.Contract {
	c := &stml.Contract{Name: name, TSX: tsx, Required: required, Props: map[string]*stml.Schema{}, Events: map[string]*stml.Schema{}}
	for i := 0; i+1 < len(props); i += 2 {
		c.Props[props[i]] = schemaOf(props[i+1])
		c.PropOrder = append(c.PropOrder, props[i])
	}
	return c
}
