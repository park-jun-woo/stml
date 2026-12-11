//ff:func feature=stml type=parser control=sequence
//ff:what readParam — data-param-<이름> 하나를 Param으로 읽는다(원천 route·item·query·carry·me·상수)
package stml

import "fmt"

// paramKinds are the sources an operation argument may come from.
var paramKinds = []SourceKind{SourceRoute, SourceItem, SourceQuery, SourceCarry, SourceMe, SourceLiteral}

// readParam reads one data-param-<name> attribute. The name is the suffix
// in camelCase, as the legacy parser derived it.
func readParam(d *decorator, el *Element, a Attr) {
	suffix := a.Name[len("data-param-"):]
	if !queryNameRe.MatchString(suffix) {
		d.report(a.Pos, CodeValue, fmt.Sprintf("%s needs a parameter name after data-param-", a.Name), "")
		return
	}
	src, err := parseSource(a.Value, a.ValuePos, paramKinds)
	if err != nil {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("%s: %s", a.Name, err), "Use "+kindList(paramKinds))
		return
	}
	el.Params = append(el.Params, Param{Name: kebabToCamel(suffix), Attr: suffix, Source: src, Pos: a.Pos})
}
