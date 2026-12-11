//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what guardParser.parseRef — ident ("." ident)* 참조를 읽어 원천으로 분류한다(끝의 생애주기 낱말은 남긴다)
package stml

import "fmt"

// parseRef parses ref := ident ("." ident)*, leaving a trailing lifecycle
// keyword unconsumed, and classifies it as a Source.
func (p *guardParser) parseRef() (Source, error) {
	first := p.peek()
	if first.kind != tokIdent {
		return Source{}, &guardError{off: first.off, msg: fmt.Sprintf("expected a reference, got %q", first.text)}
	}
	parts := []string{p.advance().text}
	for p.peek().kind == tokDot && p.peekAt(1).kind == tokIdent && !p.lifecycleTail() {
		p.advance()
		parts = append(parts, p.advance().text)
	}
	src, err := refSource(parts, p.at(first.off))
	if err != nil {
		return Source{}, &guardError{off: first.off, msg: err.Error()}
	}
	return src, nil
}
