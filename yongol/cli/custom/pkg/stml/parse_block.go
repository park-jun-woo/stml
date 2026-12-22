//ff:func feature=stml type=parser control=sequence
//ff:what parseBlock — data-in·data-out 속성 하나를 블록으로 읽는다(바깥 작은따옴표 필수, 첫 문법 오류 하나를 STP-012로)
package stml

import (
	"errors"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// parseBlock reads the value of a data-in or data-out attribute. The value
// must be quoted with single quotes (the block's own strings and keys use
// double quotes). A block is read up to its first syntax error, which is
// the one diagnostic.
func parseBlock(a Attr) (*Block, []diagnostic.Diagnostic) {
	if a.Quote != '\'' {
		return nil, []diagnostic.Diagnostic{parseDiag(a.Pos, CodeBlockSyntax, a.Name+" must be quoted with single quotes: the block uses double quotes inside", a.Name+`='{name: ctx["key"]}'`)}
	}
	p := &blockParser{src: a.Value, base: a.ValuePos}
	b, err := p.parse()
	var be *blockError
	if errors.As(err, &be) {
		return nil, []diagnostic.Diagnostic{parseDiag(p.pos(be.off), CodeBlockSyntax, a.Name+": "+be.msg, "See GRAMMAR.md, data-in / data-out")}
	}
	return b, nil
}
