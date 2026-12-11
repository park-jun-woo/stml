//ff:func feature=stml type=accessor control=iteration dimension=1
//ff:what Site.Page — 이름으로 페이지를 찾는다(없으면 nil)
package stml

// Page returns the page named name, or nil.
func (s *Site) Page(name string) *Page {
	for _, p := range s.Pages {
		if p.Name == name {
			return p
		}
	}
	return nil
}
