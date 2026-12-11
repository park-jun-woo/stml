//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml35ContractText — 계약 전용 페이지에 글자(문구)가 있는가(만들지 않으니 무시된다)
package stml

// stml35ContractText reports text on a contract-only page: nothing is
// generated from that page, so the text would be silently ignored. Labels
// and messages of a hand-written screen belong to its React (or, later, to
// the label and message dictionaries).
func stml35ContractText(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		if !contractPage(p) {
			continue
		}
		for _, el := range pageElements(p) {
			out = append(out, contractTexts(el)...)
		}
	}
	return out
}
