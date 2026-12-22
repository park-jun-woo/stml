//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.slotItems — 배열 값 항목들을 Slot 식 목록으로
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// slotItems writes the items of an array value as slots.
func (v *view) slotItems(items []stml.Value) ([]string, error) {
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, err := v.slotValue(item)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}
