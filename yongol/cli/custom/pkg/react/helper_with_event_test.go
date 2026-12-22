//ff:func feature=react type=test-helper control=sequence
//ff:what withEvent — 시험용 계약에 이벤트 하나를 더한다
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// withEvent adds event name with its payload schema to c and returns c.
func withEvent(c *stml.Contract, name string, payload *stml.Schema) *stml.Contract {
	c.Events[name] = payload
	c.EventOrder = append(c.EventOrder, name)
	return c
}
