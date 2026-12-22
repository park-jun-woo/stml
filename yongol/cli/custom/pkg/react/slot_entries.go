//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.slotEntries — 객체 값 항목들을 "키: Slot식" 목록으로
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// slotEntries writes the members of an object value as "key: slot".
func (v *view) slotEntries(entries []stml.Entry) ([]string, error) {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		s, err := v.slotValue(e.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, tsKey(e.Name)+": "+s)
	}
	return out, nil
}
