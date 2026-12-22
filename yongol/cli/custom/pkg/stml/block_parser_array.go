//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what blockParser.array — '[' 다음부터 ']'까지 값을 쉼표로 이어 읽는다(빈 배열은 nil)
package stml

// array reads the values of an array whose '[' was consumed, up to and
// including its ']'.
func (p *blockParser) array() ([]Value, error) {
	p.skipSpace()
	if p.peek() == ']' {
		p.i++
		return nil, nil
	}
	var values []Value
	for {
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		values = append(values, v)
		done, err := p.next(']')
		if err != nil || done {
			return values, err
		}
	}
}
