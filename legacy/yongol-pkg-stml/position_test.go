//ff:func feature=stml type=test control=iteration dimension=1
//ff:what position — 한글·탭·CRLF·여러 줄 속성 값에서 요소·속성·값·원천·조건식 참조·진단 위치가 바이트 칸 기준으로 맞는가
package stml

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// TestPosition parses a page written with CRLF line ends, tab indents,
// Korean text before elements and inside attribute values, and attribute
// values that span lines, and checks every kind of position the model and
// the diagnostics carry. The expected position of each row is found
// independently: the first byte of a marker that occurs once in the
// source, its line counted by '\n' and its column in bytes from the line
// start (diagnostic.Pos).
func TestPosition(t *testing.T) {
	src := "<main data-layout=\"app\">\r\n" +
		"\t<section data-fetch=\"GetA\" data-param-id=\"route.AID\">\r\n" +
		"\t\t<h1>한글 제목</h1><span data-bind=\"title\"></span><b>굵게</b>\r\n" +
		"\t\t<p data-state=\"status = '진행' &&\r\n" +
		"\t\t   ListZ.empty\">비었음</p>\r\n" +
		"\t\t<p data-state=\"kind = '완료' || GetA.loading\">불러오는 중</p>\r\n" +
		"\t\t<ul data-each=\"items\">\r\n" +
		"\t\t\t<li><a data-link=\"a-detail\" data-link-params=\"item.id\r\n" +
		"\t\t\t   -> AID\">열기</a></li>\r\n" +
		"\t\t</ul>\r\n" +
		"\t</section>\r\n" +
		"</main>\r\n"
	dir := writeSite(t, map[string]string{
		"page.html":        src,
		"a-detail.html":    `<main><section data-fetch="GetA" data-param-id="route.AID"><span data-bind="title"></span></section></main>`,
		"layouts/app.html": `<div><slot data-outlet></slot></div>`,
	})
	file := filepath.Join(dir, "page.html")
	at := func(marker string) diagnostic.Pos {
		off := strings.Index(src, marker)
		if off < 0 || strings.Count(src, marker) != 1 {
			t.Fatalf("marker %q must occur once", marker)
		}
		before := src[:off]
		return diagnostic.Pos{File: file, Line: 1 + strings.Count(before, "\n"), Col: off - strings.LastIndexByte(before, '\n')}
	}
	site, diags := ParseDir(dir)
	diags = append(diags, Check(site)...)
	page := site.Page("page")
	if page == nil {
		t.Fatal("page not parsed")
	}
	els := pageElements(page)
	byTag := func(tag string, nth int) *Element {
		for _, el := range els {
			if el.Tag == tag && nth == 0 {
				return el
			}
			if el.Tag == tag {
				nth--
			}
		}
		t.Fatalf("no <%s> #%d", tag, nth)
		return nil
	}
	diagAt := func(code string) diagnostic.Pos {
		for _, d := range diags {
			if d.Code == code && d.File == file {
				return d.Pos
			}
		}
		t.Fatalf("no %s diagnostic in %v", code, diags)
		return diagnostic.Pos{}
	}
	section, span, p1, p2, a := byTag("section", 0), byTag("span", 0), byTag("p", 0), byTag("p", 1), byTag("a", 0)
	state1, state2 := guardSources(p1.State), guardSources(p2.State)
	if len(state1) != 2 || len(state2) != 2 || len(a.LinkParams) != 1 || len(section.Params) != 1 {
		t.Fatalf("shape: state %v %v, link params %v, params %v", state1, state2, a.LinkParams, section.Params)
	}
	tests := []struct {
		what   string
		got    diagnostic.Pos
		marker string
	}{
		{"root element after nothing", byTag("main", 0).Pos, "<main"},
		{"page attribute on line 1", byTag("main", 0).Attrs[0].Pos, "data-layout"},
		{"layout ref", byTag("main", 0).Layout.Pos, "app\">"},
		{"element after CRLF and a tab", section.Pos, "<section"},
		{"data-fetch name", section.Attrs[0].Pos, "data-fetch"},
		{"data-fetch value", section.Attrs[0].ValuePos, "GetA\" "},
		{"fetch ref", section.Fetch.Pos, "GetA\" "},
		{"param attribute", section.Params[0].Pos, "data-param-id"},
		{"param source", section.Params[0].Source.Pos, "route.AID"},
		{"element after Korean text", span.Pos, "<span"},
		{"bind ref after Korean text", span.Bind.Pos, "title\""},
		{"guard value start", p1.State.Pos, "status = "},
		{"guard ref on the first line", state1[0].Pos, "status = "},
		{"guard ref on the next line of a CRLF value", state1[1].Pos, "ListZ"},
		{"guard ref after Korean literal", state2[1].Pos, "GetA.loading"},
		{"each ref after two tabs", byTag("ul", 0).Each.Pos, "items\""},
		{"link source on the first value line", a.LinkParams[0].From.Pos, "item.id"},
		{"link target on the next value line", a.LinkParams[0].To.Pos, "AID\">열기"},
		{"element after Korean on the next line", byTag("p", 1).Pos, "<p data-state=\"kind"},
		{"parse diagnostic after Korean text", diagAt("STP-003"), "<b>"},
		{"check diagnostic on the next value line", diagAt("STV-011"), "ListZ"},
	}
	for _, tt := range tests {
		if want := at(tt.marker); tt.got != want {
			t.Errorf("%s: got %d:%d (%s), want %d:%d", tt.what, tt.got.Line, tt.got.Col, tt.got.File, want.Line, want.Col)
		}
	}
	if len(diags) != 2 {
		t.Errorf("want exactly STP-003 and STV-011, got %v", diags)
	}
}
