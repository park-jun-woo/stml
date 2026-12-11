//ff:func feature=stml type=parser control=selection
//ff:what blockParser.next — 항목 뒤: 닫는 글자면 끝, 쉼표면 다음 항목(닫는 글자 앞 쉼표는 오류), 그 밖은 오류
package stml

// next reads what follows an entry or element: the closing byte (done),
// or a comma and more. A trailing comma is an error, as in JSON.
func (p *blockParser) next(closing byte) (bool, error) {
	p.skipSpace()
	switch p.peek() {
	case closing:
		p.i++
		return true, nil
	case ',':
		p.i++
		p.skipSpace()
		if p.peek() == closing {
			return false, p.fail(p.i, "trailing comma before %q", closing)
		}
		return false, nil
	}
	return false, p.fail(p.i, "expected ',' or %q, got %s", closing, p.rest())
}
