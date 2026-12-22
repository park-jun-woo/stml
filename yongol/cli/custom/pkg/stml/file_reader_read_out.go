//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readOut — data-out을 블록으로 읽는다
package stml

// readOut reads data-out.
func (r *fileReader) readOut(el *Element, a Attr) { el.Out = r.readBlock(el, a, true) }
