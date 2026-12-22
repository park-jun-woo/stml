//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readBlock — 블록 속성 하나를 읽고 요소 종류에 맞는 꼴인지 본다(문법 오류면 nil)
package stml

// readBlock parses a data-in (out false) or data-out (out true) value and
// checks its shape against the element's kind. A block with a syntax
// error is left out (nil).
func (r *fileReader) readBlock(el *Element, a Attr, out bool) *Block {
	b, diags := parseBlock(a)
	r.diags = append(r.diags, diags...)
	if b == nil {
		return nil
	}
	r.diags = append(r.diags, blockShape(el.Kind, out, a.Name, b)...)
	return b
}
