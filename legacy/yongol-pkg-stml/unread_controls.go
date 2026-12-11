//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what unreadControls — <search> 안 data-param 중 대상 fetch가 읽지 않는 것
package stml

import "fmt"

// unreadControls reports every data-param control inside search whose
// query name is not in reads.
func unreadControls(search *Element, reads map[string]bool) []finding {
	var out []finding
	for _, el := range subtree(search) {
		if el.QueryParam != nil && !reads[el.QueryParam.Name] {
			out = append(out, finding{Pos: el.QueryParam.Pos, Message: fmt.Sprintf("data-fetch %q does not read query.%s", search.SearchFor.Name, el.QueryParam.Name), Advice: fmt.Sprintf("Add data-param-<arg>=\"query.%s\" to the fetch, or remove the control", el.QueryParam.Name)})
		}
	}
	return out
}
