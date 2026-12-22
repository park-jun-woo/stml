//ff:func feature=stml type=util control=selection
//ff:what oldVocabAdvice — 모르는 data-* 속성이 옛 STML 어휘면 새 STML에서 대신 쓸 것을, 아니면 문법서를 알려 준다
package stml

import "strings"

// oldVocabAdvice says what replaced an old STML attribute (GRAMMAR.md,
// "옛 어휘 → 새 STML"), or points at the attribute table.
func oldVocabAdvice(name string) string {
	if strings.HasPrefix(name, "data-param-") {
		name = "data-param-*"
	}
	switch oldVocab[name] {
	case "":
		return "See GRAMMAR.md, attribute table, for the attributes STML reads"
	case "block":
		return "Gathered into data-in / data-out: pass values with data-in and write results with data-out"
	case "component":
		return "Drawing and its decisions belong to a component: pass the values with data-in to a data-component"
	case "query":
		return `A component event writes ctx["query"]["name"] in its data-out, and the data-fetch reads it in its data-in`
	case "session":
		return `The action writes the token with data-out='{access_token: ctx["session"]["access_token"]}'`
	case "carry":
		return `An action with data-redirect writes ctx["carry"]["name"] in its data-out; the target page reads it`
	}
	return "Gone: components are the default now (data-component with components/<name>.yaml); nothing replaces it"
}
