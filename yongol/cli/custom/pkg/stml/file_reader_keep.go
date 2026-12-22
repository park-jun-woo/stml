//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.keep — 요소 필드에 따로 담지 않는 속성(뿌리 속성, 종류 표시, outlet): Attrs에만 남는다
package stml

// keep reads nothing into el: the attribute stays in el.Attrs. Page root
// attributes are read into the Page, kind markers by elementKind.
func (r *fileReader) keep(el *Element, a Attr) {}
