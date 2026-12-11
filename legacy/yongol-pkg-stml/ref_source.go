//ff:func feature=stml type=parser control=selection
//ff:what refSource — 점으로 나눈 참조를 첫 마디로 원천 종류에 나눈다(me, env, query, route, carry, item, Op, 필드)
package stml

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// refSource classifies a dotted reference by its first part: a namespace
// prefix (me, env, query, route, carry, item) needs a name after it; an
// upper-case first part is an operation of this page; anything else is a
// response field path in scope.
func refSource(parts []string, pos diagnostic.Pos) (Source, error) {
	rest := strings.Join(parts[1:], ".")
	first, _ := utf8.DecodeRuneInString(parts[0])
	switch kind := SourceKind(parts[0]); {
	case kind == SourceMe || kind == SourceEnv || kind == SourceQuery || kind == SourceRoute || kind == SourceCarry || kind == SourceItem:
		if rest == "" {
			return Source{}, fmt.Errorf("%q needs a name after it, e.g. %s.<name>", parts[0], parts[0])
		}
		return Source{Kind: kind, Name: rest, Pos: pos}, nil
	case unicode.IsUpper(first):
		return Source{Kind: SourceOp, Op: parts[0], Name: rest, Pos: pos}, nil
	default:
		return Source{Kind: SourceField, Name: strings.Join(parts, "."), Pos: pos}, nil
	}
}
