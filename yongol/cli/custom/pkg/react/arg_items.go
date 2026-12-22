//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.argItems — 배열 값 항목들을 인자식 목록으로
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// argItems writes the items of an array value as args.
func (v *view) argItems(items []stml.Value, trig string, wrap bool) ([]string, error) {
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, err := v.argValue(item, trig, wrap)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}
