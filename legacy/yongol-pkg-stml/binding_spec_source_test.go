//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingSpec.source — 이벤트 짝이면 낱말 이벤트 이름, 아니면 허용된 값 원천을 위치와 함께 읽는다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestBindingSpecSource(t *testing.T) {
	event := bindingSpec{arrow: "->", kinds: []SourceKind{SourceEvent}}
	value := bindingSpec{arrow: "<-", kinds: []SourceKind{SourceRoute, SourceLiteral}}
	a := Attr{Value: "x <- route.Id", ValuePos: diagnostic.Pos{File: "p.html", Line: 2, Col: 20}}
	at := func(col int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 2, Col: col} }
	cases := []struct {
		spec    bindingSpec
		from    piece
		want    Source
		wantErr string
	}{
		{event, piece{"picked", 0}, Source{Kind: SourceEvent, Name: "picked", Pos: at(20)}, ""},
		{event, piece{"on.pick", 0}, Source{}, `"on.pick" is not an event name`},
		{value, piece{"route.Id", 5}, Source{Kind: SourceRoute, Name: "Id", Pos: at(25)}, ""},
		{value, piece{"'office'", 2}, Source{Kind: SourceLiteral, Name: "office", Pos: at(22)}, ""},
		{value, piece{"item.id", 0}, Source{Kind: SourceItem, Name: "id", Pos: at(20)}, `a item source ("item.id") is not allowed here; use route.<Name>, 'text' or a number`},
	}
	for _, c := range cases {
		got, err := c.spec.source(a, c.from)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if gotErr != c.wantErr || (err == nil && got != c.want) {
			t.Errorf("source(%+v) = %+v, %q; want %+v, %q", c.from, got, gotErr, c.want, c.wantErr)
		}
	}
}
