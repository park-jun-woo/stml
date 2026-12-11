//ff:func feature=stml type=rule control=sequence
//ff:what facts.redirectSegmentsAt — 요소 하나의 data-redirect 대상 경로에 마디가 있는지
package stml

import "fmt"

// redirectSegmentsAt reports a data-redirect of el to a page with route
// segments.
func (f *facts) redirectSegmentsAt(s *scope, el *Element) []finding {
	if el.Redirect == nil {
		return nil
	}
	p := f.Pages[el.Redirect.Name]
	if p == nil || len(routeParams(p.Route)) == 0 {
		return nil
	}
	return []finding{{el.Redirect.Pos, fmt.Sprintf("data-redirect goes to %s, whose route %s has segments a redirect cannot fill", p.Name, p.Route), `Redirect to a page without segments and pass values in ctx["carry"]`}}
}
