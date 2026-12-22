//ff:func feature=stml type=parser control=sequence
//ff:what blockParser.entry — "이름: 값" 하나를 읽는다
package stml

// entry reads one "name: value" pair.
func (p *blockParser) entry() (Entry, error) {
	p.skipSpace()
	start := p.i
	name, err := p.name()
	if err != nil {
		return Entry{}, err
	}
	e := Entry{Name: name, NamePos: p.pos(start)}
	p.skipSpace()
	if p.peek() != ':' {
		return Entry{}, p.fail(p.i, "expected ':' after %s, got %s", name, p.rest())
	}
	p.i++
	v, err := p.value()
	if err != nil {
		return Entry{}, err
	}
	e.Value = v
	return e, nil
}
