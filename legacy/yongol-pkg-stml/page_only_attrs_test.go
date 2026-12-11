//ff:func feature=stml type=test control=iteration dimension=1
//ff:what pageOnlyAttrs — 페이지 아닌 항목의 data-crumb-field·data-index·data-menu를 속성 이름 위치에 보고, 다른 속성은 넘긴다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestPageOnlyAttrs(t *testing.T) {
	at := func(name string, col int) Attr { return Attr{Name: name, Pos: diagnostic.Pos{Line: 1, Col: col}} }
	it := &SitemapItem{Attrs: []Attr{at("data-icon", 5), at("data-crumb-field", 15), at("data-index", 30), at("data-access", 40), at("data-menu", 50)}}
	got := pageOnlyAttrs(it)
	want := []struct {
		col  int
		name string
	}{{15, "data-crumb-field"}, {30, "data-index"}, {50, "data-menu"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, w := range want {
		if got[i].Pos.Col != w.col || got[i].Message != w.name+" on an entry without data-page" || got[i].Advice != "Move it to a page entry" {
			t.Errorf("#%d: got %+v, want %s at col %d", i, got[i], w.name, w.col)
		}
	}
	if pageOnlyAttrs(&SitemapItem{}) != nil {
		t.Error("no attrs: want nil")
	}
}
