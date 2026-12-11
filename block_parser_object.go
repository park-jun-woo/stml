//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what blockParser.object — '{' 다음부터 '}'까지 "이름: 값"을 쉼표로 이어 읽는다(빈 객체는 nil)
package stml

// object reads the entries of an object whose '{' was consumed, up to and
// including its '}'. An empty object gives nil; whether it is allowed is
// the caller's decision.
func (p *blockParser) object() ([]Entry, error) {
	p.skipSpace()
	if p.peek() == '}' {
		p.i++
		return nil, nil
	}
	var entries []Entry
	for {
		e, err := p.entry()
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
		done, err := p.next('}')
		if err != nil || done {
			return entries, err
		}
	}
}
