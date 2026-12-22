//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.argEntries — 객체 값 항목들을 "키: 인자식" 목록으로
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// argEntries writes the members of an object value as "key: arg".
func (v *view) argEntries(entries []stml.Entry, trig string, wrap bool) ([]string, error) {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		s, err := v.argValue(e.Value, trig, wrap)
		if err != nil {
			return nil, err
		}
		out = append(out, tsKey(e.Name)+": "+s)
	}
	return out, nil
}
