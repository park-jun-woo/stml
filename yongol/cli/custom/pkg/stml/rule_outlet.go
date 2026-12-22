//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleOutlet — 레이아웃마다 <slot data-outlet>이 정확히 하나인지 본다(STV-032)
package stml

// ruleOutlet reports layouts without an outlet or with more than one.
func ruleOutlet(f *facts) []finding {
	var out []finding
	for _, l := range f.Site.Layouts {
		out = append(out, outletsAt(l)...)
	}
	return out
}
