//ff:func feature=stml type=parser control=selection
//ff:what foreignAttr — 어휘에 없는 속성의 진단: 다른 파일 종류의 속성(STP-006), 모르는 data-*(STP-005, 옛 어휘면 대신 쓸 것), 그 밖 HTML 속성(STP-004)
package stml

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// foreignAttr reports an attribute outside the vocabulary of the element:
// one that another file kind reads (other names the attributes of that
// kind, where says which file), an unknown data-* attribute (with what
// replaced it when it is old STML vocabulary), or a plain HTML attribute.
func foreignAttr(a Attr, other map[string]bool, where string) []diagnostic.Diagnostic {
	switch {
	case other[a.Name]:
		return []diagnostic.Diagnostic{parseDiag(a.Pos, CodeFileKind, fmt.Sprintf("%s is read only in %s", a.Name, where), "Move it to "+where+" or remove it")}
	case strings.HasPrefix(a.Name, "data-"):
		return []diagnostic.Diagnostic{parseDiag(a.Pos, CodeUnknownData, a.Name+" is not STML vocabulary", oldVocabAdvice(a.Name))}
	}
	return []diagnostic.Diagnostic{parseDiag(a.Pos, CodeHTMLAttr, fmt.Sprintf("HTML attribute %s is not read by STML", a.Name), htmlAttrAdvice(a.Name))}
}
