//ff:func feature=stml type=parser control=sequence
//ff:what parseGuard — 조건식 글자를 구문 트리로 읽는다(참조마다 원문 위치)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// parseGuard parses a guard (grammar on GuardExpr). at maps a byte offset
// of text to its source position.
func parseGuard(text string, at func(off int) diagnostic.Pos) (*GuardExpr, error) {
	toks, err := lexGuard(text)
	if err != nil {
		return nil, err
	}
	p := &guardParser{toks: toks, at: at}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, &guardError{off: p.peek().off, msg: fmt.Sprintf("unexpected %q after the condition", p.peek().text)}
	}
	return expr, nil
}
