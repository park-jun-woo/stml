//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readNav — data-nav 표시를 읽는다
package stml

// readNav marks el as the component that draws the sitemap menu.
func (r *fileReader) readNav(el *Element, a Attr) { el.Nav = true }
