//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what Site.Layout — 이름으로 레이아웃을 찾는다(없으면 nil)
package stml

// Layout returns the layout named name, or nil.
func (s *Site) Layout(name string) *Layout {
	for _, l := range s.Layouts {
		if l.Name == name {
			return l
		}
	}
	return nil
}
