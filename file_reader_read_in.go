//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readIn — data-in을 블록으로 읽는다
package stml

// readIn reads data-in.
func (r *fileReader) readIn(el *Element, a Attr) { el.In = r.readBlock(el, a, false) }
