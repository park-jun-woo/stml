//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml06NoDataSource — data-bind·data-each·data-sort-key가 data-fetch 밖에 있는가(보여 줄 응답이 없다)
package stml

import "fmt"

// stml06NoDataSource reports a data-bind, data-each or data-sort-key with
// no data-fetch around it: there is no response to show or sort. A
// data-each on the data-fetch element itself reads that fetch; a data-bind
// in an action's data-on-success message reads the action response.
func stml06NoDataSource(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Scope.Fetch != "" {
			continue
		}
		if v.El.Bind != nil && !showsActionResult(v) {
			out = append(out, finding{Pos: v.El.Bind.Pos, Message: fmt.Sprintf("data-bind %q has no data-fetch around it", v.El.Bind.Name), Advice: "Put it inside the data-fetch element whose response holds the field"})
		}
		if v.El.Each != nil && v.El.Fetch == nil {
			out = append(out, finding{Pos: v.El.Each.Pos, Message: fmt.Sprintf("data-each %q has no data-fetch around it", v.El.Each.Name), Advice: "Put it inside (or on) the data-fetch element whose response holds the array"})
		}
		if v.El.SortKey != nil {
			out = append(out, finding{Pos: v.El.SortKey.Pos, Message: fmt.Sprintf("data-sort-key %q has no data-fetch around it", v.El.SortKey.Name), Advice: "Put the header inside the data-fetch it sorts"})
		}
	}
	return out
}
