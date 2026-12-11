//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml19DuplicateField — 한 action 안에 같은 요청 필드 입력이 둘 있는가(라디오·value 있는 체크박스 묶음은 제외)
package stml

import "fmt"

// stml19DuplicateField reports a request field with two inputs in one
// action: which value is sent would be undecided. Radio inputs share their
// data-field by design, and so do checkboxes with a value (one array
// field).
func stml19DuplicateField(site *Site) []finding {
	var out []finding
	for _, v := range pageActions(site) {
		seen := map[string]bool{}
		for _, el := range actionParts(v.El) {
			if el.Field == nil || isChoice(el) {
				continue
			}
			k := fieldKey(el)
			if seen[k] {
				out = append(out, finding{Pos: el.Field.Pos, Message: fmt.Sprintf("data-field %q has a second input in action %q", k, v.El.Action.Name), Advice: "Keep one input per field (radio inputs and valued checkboxes may share one)"})
			}
			seen[k] = true
		}
	}
	return out
}
