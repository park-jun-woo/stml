//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what facts.carried — 페이지로 data-redirect하는 action 중 carry 이름 하나를 쓰는 것이 있는지
package stml

// carried reports whether an action redirecting to page writes
// ctx["carry"][name].
func (f *facts) carried(page, name string) bool {
	for _, u := range f.Uses {
		el := u.El
		if u.Write && len(u.Ref.Path) == 2 && u.Ref.Path[0] == KeyCarry && u.Ref.Path[1] == name && el.Kind == KindAction && el.Redirect != nil && el.Redirect.Name == page {
			return true
		}
	}
	return false
}
