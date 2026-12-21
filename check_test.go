//ff:func feature=stml type=test control=iteration dimension=1
//ff:what Check — 예외가 얽힌 규칙(예약 키 쓰기 예외, 이벤트 키, 맨 data-in 이벤트의 object 계약, 사건으로 끊기는 순환, 문서 순서 무관, 레이아웃 키)이 낼 코드만 낸다
package stml

import (
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	form := "<!-- components/f.yaml -->\nevents:\n  submit: {type: object}\n<!-- components/f.tsx -->\nx\n"
	view := "<!-- components/v.yaml -->\nprops:\n  v: {type: object}\n<!-- components/v.tsx -->\nx\n"
	cases := []struct {
		name string
		site string
		want []string
	}{
		{"reader before writer", `<main><section data-component="v" data-in='{v: ctx["a"]}'></section><section data-fetch="GetA" data-out='ctx["a"]'></section></main>` + "\n" + view, nil},
		{"action writes session", `<main><form data-component="f" data-out='{submit: ctx["login"]}'></form><section data-action="Login" data-in='ctx["login"]' data-out='{token: ctx["session"]["token"]}'></section></main>` + "\n" + form, nil},
		{"component writes query", `<main><form data-component="f" data-out='{submit: ctx["query"]["q"]}'></form><section data-fetch="Find" data-in='{q: ctx["query"]["q"]}' data-out='ctx["r"]'></section><section data-component="v" data-in='{v: ctx["r"]}'></section></main>` + "\n" + form + view, nil},
		{"fetch writes query", `<main><section data-fetch="Find" data-out='{q: ctx["query"]["q"]}'></section></main>`, []string{CodeWritePath}},
		{"cycle through event", `<main><form data-component="f" data-in='{v: ctx["r"]}' data-out='{submit: ctx["e"]}'></form><section data-action="Save" data-in='ctx["e"]' data-out='ctx["r"]'></section></main>` + "\n<!-- components/f.yaml -->\nprops:\n  v: {type: object}\nevents:\n  submit: {type: object}\n<!-- components/f.tsx -->\nx\n", nil},
		{"event read twice", `<main><form data-component="f" data-out='{submit: ctx["e"]}'></form><section data-action="A" data-in='ctx["e"]'></section><section data-action="B" data-in='ctx["e"]'></section></main>` + "\n" + form, []string{CodeEventKey}},
		{"carry by fetch", `<main><section data-fetch="A" data-out='{x: ctx["carry"]["x"]}'></section></main>`, []string{CodeCarry}},
		{"page reads layout key", `<main data-layout="app"><section data-component="v" data-in='{v: ctx["me"]}'></section></main>` + "\n<!-- layouts/app.html -->\n" + `<div><section data-fetch="Me" data-out='ctx["me"]'></section><slot data-outlet></slot></div>` + "\n" + view, []string{CodeUnwrittenKey, CodeUnreadKey}},
		{"scalar event to query", `<main><form data-component="s" data-out='{search: ctx["query"]["q"]}'></form><section data-fetch="Find" data-in='{q: ctx["query"]["q"]}' data-out='ctx["r"]'></section><section data-component="v" data-in='{v: ctx["r"]}'></section></main>` + "\n<!-- components/s.yaml -->\nevents:\n  search: {type: string}\n<!-- components/s.tsx -->\nx\n" + view, nil},
		{"bare data-in of ref event", `<main><form data-component="r" data-out='{submit: ctx["e"]}'></form><section data-action="Save" data-in='ctx["e"]'></section></main>` + "\n<!-- components/r.yaml -->\nevents:\n  submit: {$ref: '#/components/schemas/Draft'}\n<!-- components/r.tsx -->\nx\n", nil},
		{"bare data-in of scalar event", `<main><section data-component="b" data-out='{click: ctx["e"]}'></section><section data-action="Delete" data-in='ctx["e"]'></section></main>` + "\n<!-- components/b.yaml -->\nevents:\n  click: {type: string}\n<!-- components/b.tsx -->\nx\n", []string{CodeActionTrigger}},
		{"query without field", `<main><form data-component="f" data-out='{submit: ctx["query"]}'></form></main>` + "\n" + form, []string{CodeWritePath}},
		{"carry by action without redirect", `<main><form data-component="f" data-out='{submit: ctx["e"]}'></form><section data-action="Save" data-in='ctx["e"]' data-out='{x: ctx["carry"]["x"]}'></section></main>` + "\n" + form, []string{CodeCarry}},
		{"unread event", `<main><form data-component="f" data-out='{submit: ctx["e"]}'></form></main>` + "\n" + form, []string{CodeEventKey}},
		{"nav outside layout", `<main><nav data-component="v" data-nav></nav></main>` + "\n" + view, []string{CodeHost}},
	}
	for _, c := range cases {
		got := siteCodes(exampleSite(t, c.site))
		slices.Sort(got)
		got = slices.Compact(got)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", c.name, got, want)
		}
	}
}
