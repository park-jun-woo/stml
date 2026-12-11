//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingSpec.read — 짝 항목을 화살표 방향대로 원천·대상(각 위치 포함)으로 읽고 꼴이 틀리면 알린다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestBindingSpecRead(t *testing.T) {
	emit := bindingSpec{arrow: "->", kinds: []SourceKind{SourceEvent}, to: isFieldPath, toWhat: "a field path"}
	props := bindingSpec{arrow: "<-", kinds: []SourceKind{SourceRoute, SourceLiteral, SourceField}, to: isIdent, toWhat: "a prop name"}
	link := bindingSpec{arrow: "->", kinds: []SourceKind{SourceItem, SourceRoute}, to: isIdent, toWhat: "a route segment name", optionalTo: true}
	at := func(col int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 2, Col: col} }
	cases := []struct {
		spec    bindingSpec
		value   string
		want    Binding
		wantErr string
	}{
		{emit, "picked -> owner.id", Binding{From: Source{Kind: SourceEvent, Name: "picked", Pos: at(20)}, To: Ref{Name: "owner.id", Pos: at(30)}}, ""},
		{props, "title <- route.Name", Binding{From: Source{Kind: SourceRoute, Name: "Name", Pos: at(29)}, To: Ref{Name: "title", Pos: at(20)}}, ""},
		{link, "item.id", Binding{From: Source{Kind: SourceItem, Name: "id", Pos: at(20)}, To: Ref{Name: "", Pos: at(27)}}, ""},
		{emit, "picked", Binding{}, `write it as "<source> -> <to>"`},
		{props, "title", Binding{}, `write it as "<to> <- <source>"`},
		{emit, "a -> b -> c", Binding{}, "has more than one arrow"},
		{props, "a <- b <- c", Binding{}, "has more than one arrow"},
		{emit, "on.x -> y", Binding{}, `"on.x" is not an event name`},
		{props, "Bad-Name <- route.X", Binding{}, `"Bad-Name" is not a prop name`},
	}
	for _, c := range cases {
		a := Attr{Value: c.value, ValuePos: at(20)}
		got, err := c.spec.read(a, piece{text: c.value, off: 0})
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if gotErr != c.wantErr || got != c.want {
			t.Errorf("read(%q) = %+v, %q; want %+v, %q", c.value, got, gotErr, c.want, c.wantErr)
		}
	}
}
