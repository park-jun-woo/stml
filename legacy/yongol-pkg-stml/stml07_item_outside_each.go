//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml07ItemOutsideEach — item.* 원천이 data-each 밖에서 쓰였는가(행이 없다)
package stml

import "fmt"

// stml07ItemOutsideEach reports an item.<field> source outside every
// data-each: there is no row to read it from.
func stml07ItemOutsideEach(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if len(v.El.Scope.Each) > 0 {
			continue
		}
		for _, s := range elementSources(v.El) {
			if s.Kind == SourceItem {
				out = append(out, finding{Pos: s.Pos, Message: fmt.Sprintf("item.%s is used outside every data-each", s.Name), Advice: "Use it inside the data-each row it reads, or use route.* / query.*"})
			}
		}
	}
	return out
}
