//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml16DuplicateErrorCase — 한 action 안에서 같은 상태·코드의 오류 문구가 둘이거나, 나머지 담당이 둘인가
package stml

// stml16DuplicateErrorCase reports a status (or status:code) covered twice
// by the data-on-error elements of one action, and a second catch-all:
// which message shows would be undecided.
func stml16DuplicateErrorCase(site *Site) []finding {
	var out []finding
	for _, v := range pageActions(site) {
		seen := map[string]bool{}
		for _, el := range actionParts(v.El) {
			if el.OnError != nil {
				out = append(out, errorCaseRepeats(el.OnError, seen)...)
			}
		}
	}
	return out
}
