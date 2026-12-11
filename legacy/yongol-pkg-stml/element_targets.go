//ff:func feature=stml type=util control=sequence
//ff:what elementTargets — 요소가 이동시키는 대상(data-link, data-nav, data-redirect)
package stml

// elementTargets returns the navigation targets an element names: its
// data-link, data-nav and data-redirect, as written.
func elementTargets(el *Element) []string {
	var out []string
	for _, r := range []*Ref{el.Link, el.Nav, el.Redirect} {
		if r != nil {
			out = append(out, r.Name)
		}
	}
	return out
}
