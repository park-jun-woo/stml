//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.reservedWrites — action out의 session·carry 쓰기를 세션 저장 인자와 이동 state 항목으로
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// reservedWrites turns the ctx["session"] and ctx["carry"] writes of an
// action into saveSession members and navigate state members.
func (v *view) reservedWrites(el *stml.Element) (session, carry []string, err error) {
	for _, w := range outWrites(el.Out) {
		s, c, err := v.reservedWrite(el, w)
		if err != nil {
			return nil, nil, err
		}
		if s != "" {
			session = append(session, s)
		}
		if c != "" {
			carry = append(carry, c)
		}
	}
	return session, carry, nil
}
