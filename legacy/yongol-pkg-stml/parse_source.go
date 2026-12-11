//ff:func feature=stml type=parser control=sequence
//ff:what parseSource — 원천 글자 하나(상수 'x'·숫자, 또는 점 경로)를 읽어 허용된 종류인지 본다
package stml

import (
	"fmt"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// parseSource reads one value source: a quoted literal ('office'), an
// integer, or a dotted reference classified by refSource. The kind must be
// one of kinds.
func parseSource(text string, pos diagnostic.Pos, kinds []SourceKind) (Source, error) {
	src := Source{Kind: SourceLiteral, Name: text, Pos: pos}
	quoted := len(text) >= 2 && text[0] == '\'' && text[len(text)-1] == '\''
	if quoted {
		src.Name = text[1 : len(text)-1]
	}
	var err error
	if !quoted && !isNumber(text) {
		if !isFieldPath(text) {
			return Source{}, fmt.Errorf("%q is not a source", text)
		}
		src, err = refSource(strings.Split(text, "."), pos)
	}
	if err == nil && !slices.Contains(kinds, src.Kind) {
		err = fmt.Errorf("a %s source (%q) is not allowed here; use %s", src.Kind, text, kindList(kinds))
	}
	return src, err
}
