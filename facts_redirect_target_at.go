//ff:func feature=stml type=rule control=sequence
//ff:what facts.redirectTargetAt — 요소 하나의 data-redirect가 페이지를 가리키는지
package stml

import "fmt"

// redirectTargetAt reports a data-redirect of el that names no page.
func (f *facts) redirectTargetAt(s *scope, el *Element) []finding {
	if el.Redirect == nil || f.Pages[el.Redirect.Name] != nil {
		return nil
	}
	return []finding{{el.Redirect.Pos, fmt.Sprintf("data-redirect names %s, which is no page (%s.html)", el.Redirect.Name, el.Redirect.Name), "Name a page file of this frontend directory"}}
}
